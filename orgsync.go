package youdu

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/woeoio/youdu/model"
)

// 组织同步进度阶段常量。
const (
	OrgSyncPhaseFetchDept  = "fetch_dept"
	OrgSyncPhaseFetchUser  = "fetch_user"
	OrgSyncPhaseCreateDept = "create_dept"
	OrgSyncPhaseUpdateDept = "update_dept"
	OrgSyncPhaseDeleteDept = "delete_dept"
	OrgSyncPhaseCreateUser = "create_user"
	OrgSyncPhaseUpdateUser = "update_user"
	OrgSyncPhaseDeleteUser = "delete_user"
	OrgSyncPhaseDone       = "done"
)

// 用户批量删除接口单次上限。
const maxUserBatchDelete = 200

// OrgSnapshot 组织架构快照：部门列表与用户列表。
type OrgSnapshot struct {
	Depts []model.DepartmentInfo // 不含根部门（id=0）
	Users []model.UserInfo
}

// OrgSyncProgress 组织同步进度事件。Done/Total 表示当前阶段已完成/总数；Total 为 0 表示总数未知（如拉取部门阶段）。
type OrgSyncProgress struct {
	Phase   string // 阶段，见 OrgSyncPhase* 常量
	Done    int
	Total   int
	Message string
}

// OrgSyncOptions 组织同步高阶封装选项。
type OrgSyncOptions struct {
	// Concurrency 并发度（拉取与写入用户的并发请求数），<=0 时默认 4。
	Concurrency int
	// Retry 单个变更操作的重试配置，nil 时使用 DefaultRetryConfig()。
	Retry *RetryConfig
	// OnProgress 进度回调；SDK 内部串行调用，可安全更新 UI/日志。
	OnProgress func(OrgSyncProgress)
	// DryRun 仅计算差异不执行写入（仅 SyncOrg 使用）。
	DryRun bool
}

func (o OrgSyncOptions) concurrency() int {
	if o.Concurrency > 0 {
		return o.Concurrency
	}
	return 4
}

func (o OrgSyncOptions) retryConfig() RetryConfig {
	if o.Retry != nil {
		return *o.Retry
	}
	return DefaultRetryConfig()
}

type progressReporter struct {
	fn func(OrgSyncProgress)
	mu sync.Mutex
}

func (p *progressReporter) report(ev OrgSyncProgress) {
	if p.fn == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.fn(ev)
}

// OrgDiff 当前快照与目标快照的差异。
type OrgDiff struct {
	DeptsToCreate []model.DepartmentInfo
	DeptsToUpdate []model.DepartmentInfo
	DeptsToDelete []model.DepartmentInfo
	UsersToCreate []model.UserInfo
	UsersToUpdate []model.UserInfo
	UsersToDelete []model.UserInfo
}

// IsEmpty 判断差异是否为空（无需任何变更）。
func (d *OrgDiff) IsEmpty() bool {
	if d == nil {
		return true
	}
	return len(d.DeptsToCreate) == 0 && len(d.DeptsToUpdate) == 0 && len(d.DeptsToDelete) == 0 &&
		len(d.UsersToCreate) == 0 && len(d.UsersToUpdate) == 0 && len(d.UsersToDelete) == 0
}

// Summary 返回差异数量摘要，便于日志输出。
func (d *OrgDiff) Summary() string {
	if d == nil {
		return "无差异"
	}
	return fmt.Sprintf("部门 新增%d/更新%d/删除%d，用户 新增%d/更新%d/删除%d",
		len(d.DeptsToCreate), len(d.DeptsToUpdate), len(d.DeptsToDelete),
		len(d.UsersToCreate), len(d.UsersToUpdate), len(d.UsersToDelete))
}

// FetchOrgSnapshot 拉取当前组织架构快照：广度优先遍历所有部门（并发受 Concurrency 控制），
// 再并发拉取各部门详细用户列表并按 userId 合并去重。
func FetchOrgSnapshot(ctx context.Context, org *Org, opts OrgSyncOptions) (*OrgSnapshot, error) {
	if org == nil {
		return nil, errors.New("org 不能为空")
	}
	ctx = contextOrBackground(ctx)
	rep := &progressReporter{fn: opts.OnProgress}
	concurrency := opts.concurrency()

	deptMap := make(map[int]model.DepartmentInfo)
	visited := map[int]bool{0: true}
	pending := []int{0}

	for len(pending) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		level := pending
		pending = nil
		var mu sync.Mutex
		err := runConcurrent(ctx, concurrency, len(level), func(ctx context.Context, i int) error {
			id := level[i]
			depts, err := org.WithContext(ctx).DepartmentListGet(id)
			if err != nil {
				return fmt.Errorf("获取部门[%d]子部门列表失败: %w", id, err)
			}
			mu.Lock()
			defer mu.Unlock()
			for _, d := range depts.DeptList {
				if d.Id == 0 || visited[d.Id] {
					continue
				}
				visited[d.Id] = true
				deptMap[d.Id] = d
				pending = append(pending, d.Id)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseFetchDept, Done: len(deptMap), Total: 0})
	}

	// 拉取各部门（含根部门 0）的详细用户列表并合并去重
	deptIDs := make([]int, 0, len(deptMap)+1)
	deptIDs = append(deptIDs, 0)
	for id := range deptMap {
		deptIDs = append(deptIDs, id)
	}
	sort.Ints(deptIDs)

	usersMap := make(map[string]*model.UserInfo)
	var usersMu sync.Mutex
	var done int64
	err := runConcurrent(ctx, concurrency, len(deptIDs), func(ctx context.Context, i int) error {
		id := deptIDs[i]
		list, err := org.WithContext(ctx).DeptUsersDetailListGet(strconv.Itoa(id))
		if err != nil {
			return fmt.Errorf("获取部门[%d]用户列表失败: %w", id, err)
		}
		usersMu.Lock()
		for _, u := range list.UserList {
			if u.UserId == "" {
				continue
			}
			if existing, ok := usersMap[u.UserId]; ok {
				mergeUserInfo(existing, u)
			} else {
				cp := u
				usersMap[u.UserId] = &cp
			}
		}
		usersMu.Unlock()
		d := atomic.AddInt64(&done, 1)
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseFetchUser, Done: int(d), Total: len(deptIDs)})
		return nil
	})
	if err != nil {
		return nil, err
	}

	snap := &OrgSnapshot{}
	for _, d := range deptMap {
		snap.Depts = append(snap.Depts, d)
	}
	sort.Slice(snap.Depts, func(i, j int) bool { return snap.Depts[i].Id < snap.Depts[j].Id })
	for _, u := range usersMap {
		snap.Users = append(snap.Users, *u)
	}
	sort.Slice(snap.Users, func(i, j int) bool { return snap.Users[i].UserId < snap.Users[j].UserId })
	return snap, nil
}

// mergeUserInfo 合并同一用户在不同部门列表中的信息：补齐缺失字段并合并部门列表。
func mergeUserInfo(dst *model.UserInfo, src model.UserInfo) {
	if dst.Name == "" {
		dst.Name = src.Name
	}
	if dst.Mobile == "" {
		dst.Mobile = src.Mobile
	}
	if dst.Phone == "" {
		dst.Phone = src.Phone
	}
	if dst.Email == "" {
		dst.Email = src.Email
	}
	if dst.ShortCode == "" {
		dst.ShortCode = src.ShortCode
	}
	if len(dst.Attrs) == 0 && len(src.Attrs) > 0 {
		dst.Attrs = append([]model.UserInfoAttr(nil), src.Attrs...)
	}
	dst.Dept = unionInts(dst.Dept, src.Dept)
	seen := make(map[int]bool, len(dst.DeptDetail))
	for _, dd := range dst.DeptDetail {
		seen[dd.DeptID] = true
	}
	for _, dd := range src.DeptDetail {
		if !seen[dd.DeptID] {
			seen[dd.DeptID] = true
			dst.DeptDetail = append(dst.DeptDetail, dd)
		}
	}
}

func unionInts(a, b []int) []int {
	if len(b) == 0 {
		return a
	}
	seen := make(map[int]bool, len(a)+len(b))
	out := make([]int, 0, len(a)+len(b))
	for _, v := range append(append([]int(nil), a...), b...) {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

// deptDepth 计算部门在树中的深度（父部门链长度），带环保护。
func deptDepth(id int, parents map[int]int) int {
	depth := 0
	seen := make(map[int]bool)
	cur := id
	for {
		if seen[cur] {
			return depth
		}
		seen[cur] = true
		parent, ok := parents[cur]
		if !ok || parent == 0 {
			return depth
		}
		depth++
		cur = parent
	}
}

// deptEqual 比较部门是否需要更新：Name/ParentId 始终比较；
// SortId=0（自动生成）与 Alias="" 在目标中视为未指定，不参与比较。
func deptEqual(cur, want model.DepartmentInfo) bool {
	if cur.Name != want.Name || cur.ParentId != want.ParentId {
		return false
	}
	if want.SortId != 0 && cur.SortId != want.SortId {
		return false
	}
	if want.Alias != "" && cur.Alias != want.Alias {
		return false
	}
	return true
}

func normalizeUser(u model.UserInfo) model.UserInfo {
	n := u
	n.EnableState = 0
	n.Dept = append([]int(nil), u.Dept...)
	sort.Ints(n.Dept)
	n.DeptDetail = append([]model.UserInfoDeptDetail(nil), u.DeptDetail...)
	sort.Slice(n.DeptDetail, func(i, j int) bool { return n.DeptDetail[i].DeptID < n.DeptDetail[j].DeptID })
	if len(u.Attrs) > 0 {
		n.Attrs = append([]model.UserInfoAttr(nil), u.Attrs...)
		sort.Slice(n.Attrs, func(i, j int) bool { return n.Attrs[i].Name < n.Attrs[j].Name })
	}
	return n
}

func userEqual(cur, want model.UserInfo) bool {
	return reflect.DeepEqual(normalizeUser(cur), normalizeUser(want))
}

// DiffOrgSnapshots 对比当前快照与目标快照生成需执行的变更（按部门 Id 与用户 UserId 匹配）。
// 部门新增/更新按层级从浅到深排序（保证先建父部门），部门删除按层级从深到浅排序。
func DiffOrgSnapshots(current, desired *OrgSnapshot) *OrgDiff {
	diff := &OrgDiff{}
	if desired == nil {
		return diff
	}
	if current == nil {
		current = &OrgSnapshot{}
	}

	curDepts := make(map[int]model.DepartmentInfo, len(current.Depts))
	for _, d := range current.Depts {
		if d.Id > 0 {
			curDepts[d.Id] = d
		}
	}
	desDepts := make(map[int]model.DepartmentInfo, len(desired.Depts))
	for _, d := range desired.Depts {
		if d.Id > 0 {
			desDepts[d.Id] = d
		}
	}
	parents := make(map[int]int, len(curDepts)+len(desDepts))
	for id, d := range curDepts {
		parents[id] = d.ParentId
	}
	for id, d := range desDepts {
		parents[id] = d.ParentId
	}
	depth := func(id int) int { return deptDepth(id, parents) }

	for id, want := range desDepts {
		cur, ok := curDepts[id]
		if !ok {
			diff.DeptsToCreate = append(diff.DeptsToCreate, want)
		} else if !deptEqual(cur, want) {
			diff.DeptsToUpdate = append(diff.DeptsToUpdate, want)
		}
	}
	for id, cur := range curDepts {
		if _, ok := desDepts[id]; !ok {
			diff.DeptsToDelete = append(diff.DeptsToDelete, cur)
		}
	}
	sort.Slice(diff.DeptsToCreate, func(i, j int) bool {
		di, dj := depth(diff.DeptsToCreate[i].Id), depth(diff.DeptsToCreate[j].Id)
		if di != dj {
			return di < dj
		}
		return diff.DeptsToCreate[i].Id < diff.DeptsToCreate[j].Id
	})
	sort.Slice(diff.DeptsToUpdate, func(i, j int) bool {
		return diff.DeptsToUpdate[i].Id < diff.DeptsToUpdate[j].Id
	})
	sort.Slice(diff.DeptsToDelete, func(i, j int) bool {
		di, dj := depth(diff.DeptsToDelete[i].Id), depth(diff.DeptsToDelete[j].Id)
		if di != dj {
			return di > dj
		}
		return diff.DeptsToDelete[i].Id < diff.DeptsToDelete[j].Id
	})

	curUsers := make(map[string]model.UserInfo, len(current.Users))
	for _, u := range current.Users {
		if u.UserId != "" {
			curUsers[u.UserId] = u
		}
	}
	desUsers := make(map[string]model.UserInfo, len(desired.Users))
	for _, u := range desired.Users {
		if u.UserId != "" {
			desUsers[u.UserId] = u
		}
	}
	for id, want := range desUsers {
		cur, ok := curUsers[id]
		if !ok {
			diff.UsersToCreate = append(diff.UsersToCreate, want)
		} else if !userEqual(cur, want) {
			updated := want
			updated.EnableState = 0 // 用户更新接口不支持 EnableState
			diff.UsersToUpdate = append(diff.UsersToUpdate, updated)
		}
	}
	for id, cur := range curUsers {
		if _, ok := desUsers[id]; !ok {
			diff.UsersToDelete = append(diff.UsersToDelete, cur)
		}
	}
	sort.Slice(diff.UsersToCreate, func(i, j int) bool { return diff.UsersToCreate[i].UserId < diff.UsersToCreate[j].UserId })
	sort.Slice(diff.UsersToUpdate, func(i, j int) bool { return diff.UsersToUpdate[i].UserId < diff.UsersToUpdate[j].UserId })
	sort.Slice(diff.UsersToDelete, func(i, j int) bool { return diff.UsersToDelete[i].UserId < diff.UsersToDelete[j].UserId })
	return diff
}

// ApplyOrgDiff 执行组织差异变更：先创建/更新部门，再创建/更新用户，然后批量删除多余用户，最后删除多余部门。
// 每个变更操作按 Options.Retry（默认 DefaultRetryConfig）重试，用户操作按 Concurrency 并发。
func ApplyOrgDiff(ctx context.Context, org *Org, diff *OrgDiff, opts OrgSyncOptions) error {
	if org == nil {
		return errors.New("org 不能为空")
	}
	if diff == nil || diff.IsEmpty() {
		return nil
	}
	ctx = contextOrBackground(ctx)
	rep := &progressReporter{fn: opts.OnProgress}
	retry := opts.retryConfig()
	client := org.client()
	concurrency := opts.concurrency()

	// 1. 创建部门（按层级从浅到深串行，确保父部门先创建）
	for i, d := range diff.DeptsToCreate {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, _, err := client.apiCallWithRetry(ctx, API_PATH_DEPT_CREATE, d, retry); err != nil {
			return fmt.Errorf("创建部门[%d %s]失败: %w", d.Id, d.Name, err)
		}
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseCreateDept, Done: i + 1, Total: len(diff.DeptsToCreate)})
	}

	// 2. 更新部门（并发）
	if err := runConcurrent(ctx, concurrency, len(diff.DeptsToUpdate), func(ctx context.Context, i int) error {
		d := diff.DeptsToUpdate[i]
		if _, _, err := client.apiCallWithRetry(ctx, API_PATH_DEPT_UPDATE, d, retry); err != nil {
			return fmt.Errorf("更新部门[%d %s]失败: %w", d.Id, d.Name, err)
		}
		return nil
	}); err != nil {
		return err
	}
	if len(diff.DeptsToUpdate) > 0 {
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseUpdateDept, Done: len(diff.DeptsToUpdate), Total: len(diff.DeptsToUpdate)})
	}

	// 3. 创建用户（并发）
	var createUserDone atomic.Int64
	if err := runConcurrent(ctx, concurrency, len(diff.UsersToCreate), func(ctx context.Context, i int) error {
		u := diff.UsersToCreate[i]
		if _, _, err := client.apiCallWithRetry(ctx, API_PATH_USER_CREATE, u, retry); err != nil {
			return fmt.Errorf("创建用户[%s]失败: %w", u.UserId, err)
		}
		done := createUserDone.Add(1)
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseCreateUser, Done: int(done), Total: len(diff.UsersToCreate)})
		return nil
	}); err != nil {
		return err
	}

	// 4. 更新用户（并发）
	var updateUserDone atomic.Int64
	if err := runConcurrent(ctx, concurrency, len(diff.UsersToUpdate), func(ctx context.Context, i int) error {
		u := diff.UsersToUpdate[i]
		if _, _, err := client.apiCallWithRetry(ctx, API_PATH_USER_UPDATE, u, retry); err != nil {
			return fmt.Errorf("更新用户[%s]失败: %w", u.UserId, err)
		}
		done := updateUserDone.Add(1)
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseUpdateUser, Done: int(done), Total: len(diff.UsersToUpdate)})
		return nil
	}); err != nil {
		return err
	}

	// 5. 删除用户（batchdelete 每批最多 200 个）
	if len(diff.UsersToDelete) > 0 {
		done := 0
		total := len(diff.UsersToDelete)
		for start := 0; start < total; start += maxUserBatchDelete {
			if err := ctx.Err(); err != nil {
				return err
			}
			end := start + maxUserBatchDelete
			if end > total {
				end = total
			}
			ids := make([]string, 0, end-start)
			for _, u := range diff.UsersToDelete[start:end] {
				ids = append(ids, u.UserId)
			}
			if _, _, err := client.apiCallWithRetry(ctx, API_PATH_USER_BATCH_DELETE, model.UserBatchDeleteReq{DelList: ids}, retry); err != nil {
				return fmt.Errorf("批量删除用户失败（%d 个，首个=%s）: %w", len(ids), ids[0], err)
			}
			done = end
			rep.report(OrgSyncProgress{Phase: OrgSyncPhaseDeleteUser, Done: done, Total: total})
		}
	}

	// 6. 删除部门（按层级从深到浅串行，确保子部门先删除）
	for i, d := range diff.DeptsToDelete {
		if err := ctx.Err(); err != nil {
			return err
		}
		apiPath := fmt.Sprintf("%s?id=%d", API_PATH_DEPT_DELETE, d.Id)
		if _, _, err := client.apiCallWithRetry(ctx, apiPath, nil, retry); err != nil {
			return fmt.Errorf("删除部门[%d %s]失败: %w", d.Id, d.Name, err)
		}
		rep.report(OrgSyncProgress{Phase: OrgSyncPhaseDeleteDept, Done: i + 1, Total: len(diff.DeptsToDelete)})
	}

	rep.report(OrgSyncProgress{Phase: OrgSyncPhaseDone})
	return nil
}

// SyncOrg 组织同步高阶入口：拉取当前快照 → 计算差异 → （非 DryRun 时）执行差异。
// 返回计算出的差异（即使执行失败也会返回差异以便排查）。desired 为期望的全量组织快照。
func SyncOrg(ctx context.Context, org *Org, desired *OrgSnapshot, opts OrgSyncOptions) (*OrgDiff, error) {
	if org == nil {
		return nil, errors.New("org 不能为空")
	}
	if desired == nil {
		return nil, errors.New("desired 快照不能为空")
	}
	current, err := FetchOrgSnapshot(ctx, org, opts)
	if err != nil {
		return nil, fmt.Errorf("获取当前组织快照失败: %w", err)
	}
	diff := DiffOrgSnapshots(current, desired)
	if opts.DryRun || diff.IsEmpty() {
		return diff, nil
	}
	if err := ApplyOrgDiff(ctx, org, diff, opts); err != nil {
		return diff, err
	}
	return diff, nil
}

// runConcurrent 以固定并发度执行 total 个任务，遇到首个错误取消其余任务并返回该错误。
func runConcurrent(ctx context.Context, concurrency, total int, fn func(ctx context.Context, i int) error) error {
	if total <= 0 {
		return nil
	}
	if concurrency <= 0 {
		concurrency = 1
	}
	if concurrency > total {
		concurrency = total
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)
	jobs := make(chan int)
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := fn(ctx, i); err != nil {
					errOnce.Do(func() {
						firstErr = err
						cancel()
					})
					return
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for i := 0; i < total; i++ {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	return ctx.Err()
}

// ReplaceAllAndWait 发起全量覆盖并轮询任务结果直到成功（result=3）或失败（result=4）。
// pollInterval <=0 时默认 2 秒；onProgress 每次轮询都会回调当前任务状态（可为 nil）。
func (o *OrgReplace) ReplaceAllAndWait(ctx context.Context, data model.ReplaceAllReq, pollInterval time.Duration, onProgress func(*model.JobResult)) (*model.JobResult, error) {
	ctx = contextOrBackground(ctx)
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}
	ro := o.WithContext(ctx)
	jobId, err := ro.ReplaceAll(data)
	if err != nil {
		return nil, err
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		res, err := ro.GetJobResult(jobId)
		if err != nil {
			return nil, err
		}
		if onProgress != nil {
			onProgress(res)
		}
		switch res.Result {
		case 3: // 任务成功完成
			return res, nil
		case 4: // 任务失败
			return res, fmt.Errorf("全量覆盖任务 %s 执行失败: %s", jobId, res.Desc)
		case 1, 2: // 进行中 / 已有相同任务
		default:
			return res, fmt.Errorf("全量覆盖任务 %s 返回未知状态 %d: %s", jobId, res.Result, res.Desc)
		}
		if err := sleepWithContext(ctx, pollInterval); err != nil {
			return res, err
		}
	}
}
