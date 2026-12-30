package youdu

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/woeoio/youdu/model"
)

func TestFetchOrgSnapshotAndDiff(t *testing.T) {
	resetTestState()
	var userListCalls int64
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_DEPT_LIST:
			id, _ := strconv.Atoi(r.URL.Query().Get("id"))
			var depts []model.DepartmentInfo
			switch id {
			case 0:
				depts = []model.DepartmentInfo{
					{Id: 0, Name: "总部", ParentId: 0},
					{Id: 1, Name: "研发部", ParentId: 0, SortId: 1},
					{Id: 2, Name: "市场部", ParentId: 0, SortId: 2},
				}
			case 1:
				depts = []model.DepartmentInfo{
					{Id: 1, Name: "研发部", ParentId: 0, SortId: 1},
					{Id: 3, Name: "前端组", ParentId: 1, SortId: 1},
				}
			case 2:
				depts = []model.DepartmentInfo{{Id: 2, Name: "市场部", ParentId: 0, SortId: 2}}
			case 3:
				depts = []model.DepartmentInfo{{Id: 3, Name: "前端组", ParentId: 1, SortId: 1}}
			default:
				t.Errorf("unexpected dept id %d", id)
			}
			m.writeEncrypted(w, model.DepartmentList{DeptList: depts})
		case API_PATH_DEPT_USERS_DETAIL:
			atomic.AddInt64(&userListCalls, 1)
			deptId, _ := strconv.Atoi(r.URL.Query().Get("deptId"))
			var users []model.UserInfo
			switch deptId {
			case 0:
				users = []model.UserInfo{
					{UserId: "u1", Name: "张三", Gender: 0, Dept: []int{1}, DeptDetail: []model.UserInfoDeptDetail{{DeptID: 1, Position: "工程师"}}},
					{UserId: "u2", Name: "李四", Gender: 1, Dept: []int{2}},
				}
			case 1:
				users = []model.UserInfo{
					{UserId: "u1", Name: "张三", Gender: 0, Mobile: "13800000001", Dept: []int{1}},
					{UserId: "u3", Name: "王五", Gender: 0, Dept: []int{3}},
				}
			case 2:
				users = []model.UserInfo{{UserId: "u2", Name: "李四", Gender: 1, Dept: []int{2}}}
			case 3:
				users = []model.UserInfo{{UserId: "u3", Name: "王五", Gender: 0, Dept: []int{3}}}
			default:
				t.Errorf("unexpected user list deptId %d", deptId)
			}
			m.writeEncrypted(w, model.DeptUserDetailList{UserList: users})
		default:
			t.Errorf("unexpected path %s", path)
		}
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var phases []string
	var phaseMu sync.Mutex
	opts := OrgSyncOptions{
		Concurrency: 3,
		OnProgress: func(p OrgSyncProgress) {
			phaseMu.Lock()
			phases = append(phases, p.Phase)
			if p.Phase == OrgSyncPhaseFetchUser && p.Total <= 0 {
				t.Errorf("fetch_user progress missing total: %+v", p)
			}
			if p.Done < 0 || p.Total < 0 || (p.Total > 0 && p.Done > p.Total) {
				t.Errorf("invalid progress: %+v", p)
			}
			phaseMu.Unlock()
		},
	}
	snap, err := FetchOrgSnapshot(context.Background(), c.Org(), opts)
	if err != nil {
		t.Fatalf("FetchOrgSnapshot: %v", err)
	}
	if len(snap.Depts) != 3 {
		t.Fatalf("depts = %d, want 3 (excluding root): %+v", len(snap.Depts), snap.Depts)
	}
	for _, d := range snap.Depts {
		if d.Id == 0 {
			t.Fatal("root dept should not be in snapshot")
		}
	}
	if len(snap.Users) != 3 {
		t.Fatalf("users = %d, want 3 unique users: %+v", len(snap.Users), snap.Users)
	}
	byID := map[string]model.UserInfo{}
	for _, u := range snap.Users {
		byID[u.UserId] = u
	}
	// u1 由 dept 0 与 dept 1 合并而来
	if byID["u1"].Mobile != "13800000001" {
		t.Fatalf("expected merged mobile for u1, got %+v", byID["u1"])
	}
	if len(byID["u1"].DeptDetail) != 1 || byID["u1"].DeptDetail[0].Position != "工程师" {
		t.Fatalf("expected deptDetail preserved for u1, got %+v", byID["u1"])
	}
	if len(phases) == 0 || !containsString(phases, OrgSyncPhaseFetchUser) || !containsString(phases, OrgSyncPhaseFetchDept) {
		t.Fatalf("missing progress phases: %v", phases)
	}

	// 无差异对比
	if diff := DiffOrgSnapshots(snap, snap); !diff.IsEmpty() {
		t.Fatalf("same snapshot should have empty diff, got %s", diff.Summary())
	}

	// 目标快照：新增部门 4（父 1）、5（父 4）；修改部门 2 名称；删除部门 3
	desired := &OrgSnapshot{
		Depts: []model.DepartmentInfo{
			{Id: 1, Name: "研发部", ParentId: 0, SortId: 1},
			{Id: 2, Name: "市场部(新)", ParentId: 0, SortId: 2},
			{Id: 4, Name: "后端组", ParentId: 1},
			{Id: 5, Name: "Go小组", ParentId: 4},
		},
		Users: []model.UserInfo{
			{UserId: "u1", Name: "张三", Gender: 0, Mobile: "13800000001", Dept: []int{1}, DeptDetail: []model.UserInfoDeptDetail{{DeptID: 1, Position: "工程师"}}},
			{UserId: "u2", Name: "李四改", Gender: 1, Dept: []int{2}},
			{UserId: "u4", Name: "新人", Gender: 0, Dept: []int{4}},
		},
	}
	diff := DiffOrgSnapshots(snap, desired)
	if len(diff.DeptsToCreate) != 2 || len(diff.DeptsToUpdate) != 1 || len(diff.DeptsToDelete) != 1 {
		t.Fatalf("unexpected dept diff: %s", diff.Summary())
	}
	// 新增部门按层级浅到深
	if diff.DeptsToCreate[0].Id != 4 || diff.DeptsToCreate[1].Id != 5 {
		t.Fatalf("dept create order should be parent first: %+v", diff.DeptsToCreate)
	}
	if diff.DeptsToUpdate[0].Id != 2 || diff.DeptsToUpdate[0].Name != "市场部(新)" {
		t.Fatalf("unexpected dept update: %+v", diff.DeptsToUpdate)
	}
	if diff.DeptsToDelete[0].Id != 3 {
		t.Fatalf("unexpected dept delete: %+v", diff.DeptsToDelete)
	}
	if len(diff.UsersToCreate) != 1 || diff.UsersToCreate[0].UserId != "u4" {
		t.Fatalf("unexpected user create: %+v", diff.UsersToCreate)
	}
	if len(diff.UsersToUpdate) != 1 || diff.UsersToUpdate[0].UserId != "u2" {
		t.Fatalf("unexpected user update: %+v", diff.UsersToUpdate)
	}
	if len(diff.UsersToDelete) != 1 || diff.UsersToDelete[0].UserId != "u3" {
		t.Fatalf("unexpected user delete: %+v", diff.UsersToDelete)
	}
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func TestApplyOrgDiffOperationsAndProgress(t *testing.T) {
	resetTestState()
	var mu sync.Mutex
	var ops []string
	record := func(s string) {
		mu.Lock()
		ops = append(ops, s)
		mu.Unlock()
	}
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_DEPT_CREATE:
			var d model.DepartmentInfo
			_ = json.Unmarshal(plaintext, &d)
			record("dept_create:" + strconv.Itoa(d.Id))
			m.writeEncrypted(w, map[string]any{"id": d.Id})
		case API_PATH_DEPT_UPDATE:
			var d model.DepartmentInfo
			_ = json.Unmarshal(plaintext, &d)
			record("dept_update:" + strconv.Itoa(d.Id))
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case API_PATH_DEPT_DELETE:
			record("dept_delete:" + r.URL.Query().Get("id"))
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case API_PATH_USER_CREATE:
			var u model.UserInfo
			_ = json.Unmarshal(plaintext, &u)
			record("user_create:" + u.UserId)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case API_PATH_USER_UPDATE:
			var u model.UserInfo
			_ = json.Unmarshal(plaintext, &u)
			record("user_update:" + u.UserId)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case API_PATH_USER_BATCH_DELETE:
			var req model.UserBatchDeleteReq
			_ = json.Unmarshal(plaintext, &req)
			record("user_batch_delete:" + strconv.Itoa(len(req.DelList)))
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		default:
			t.Errorf("unexpected path %s", path)
		}
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// 构造差异：创建 2 个部门（父 10、子 11 先父后子）、删除父 20 子 21（先子后父）、
	// 创建/更新用户各 2 个、删除 205 个用户（分 200+5 两批）
	diff := &OrgDiff{
		DeptsToCreate: []model.DepartmentInfo{
			{Id: 10, Name: "父部门", ParentId: 0},
			{Id: 11, Name: "子部门", ParentId: 10},
		},
		DeptsToUpdate: []model.DepartmentInfo{{Id: 12, Name: "改名部门", ParentId: 0}},
		DeptsToDelete: []model.DepartmentInfo{
			{Id: 21, Name: "子部门", ParentId: 20},
			{Id: 20, Name: "父部门", ParentId: 0},
		},
		UsersToCreate: []model.UserInfo{
			{UserId: "cu1", Name: "新1", Dept: []int{10}},
			{UserId: "cu2", Name: "新2", Dept: []int{10}},
		},
		UsersToUpdate: []model.UserInfo{
			{UserId: "uu1", Name: "改1", Dept: []int{10}},
			{UserId: "uu2", Name: "改2", Dept: []int{10}},
		},
	}
	for i := 0; i < 205; i++ {
		diff.UsersToDelete = append(diff.UsersToDelete, model.UserInfo{UserId: "du" + strconv.Itoa(i)})
	}

	var progress []OrgSyncProgress
	var pMu sync.Mutex
	opts := OrgSyncOptions{
		Concurrency: 2,
		Retry:       &RetryConfig{MaxRetries: 1, InitialRetryInterval: time.Millisecond, EnableRetry: true},
		OnProgress: func(p OrgSyncProgress) {
			pMu.Lock()
			progress = append(progress, p)
			pMu.Unlock()
		},
	}
	if err := ApplyOrgDiff(context.Background(), c.Org(), diff, opts); err != nil {
		t.Fatalf("ApplyOrgDiff: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	idx := func(op string) int {
		for i, o := range ops {
			if o == op {
				return i
			}
		}
		t.Fatalf("operation %s not found in %v", op, ops)
		return -1
	}
	// 部门创建顺序与删除顺序
	if idx("dept_create:10") > idx("dept_create:11") {
		t.Fatalf("parent dept should be created before child: %v", ops)
	}
	if idx("dept_delete:21") > idx("dept_delete:20") {
		t.Fatalf("child dept should be deleted before parent: %v", ops)
	}
	// 批量删除用户分两批 200 + 5
	count200, count5 := 0, 0
	for _, o := range ops {
		if o == "user_batch_delete:200" {
			count200++
		}
		if o == "user_batch_delete:5" {
			count5++
		}
	}
	if count200 != 1 || count5 != 1 {
		t.Fatalf("expected batch delete 200 + 5, got %v", ops)
	}
	if idx("dept_create:10") > idx("user_create:cu1") {
		t.Fatalf("depts should be created before users: %v", ops)
	}
	if idx("user_batch_delete:200") > idx("dept_delete:21") {
		t.Fatalf("users should be deleted before depts: %v", ops)
	}

	pMu.Lock()
	defer pMu.Unlock()
	seen := map[string]int{}
	for _, p := range progress {
		seen[p.Phase]++
	}
	for _, phase := range []string{
		OrgSyncPhaseCreateDept, OrgSyncPhaseUpdateDept, OrgSyncPhaseCreateUser,
		OrgSyncPhaseUpdateUser, OrgSyncPhaseDeleteUser, OrgSyncPhaseDeleteDept, OrgSyncPhaseDone,
	} {
		if seen[phase] == 0 {
			t.Errorf("missing progress phase %s in %+v", phase, progress)
		}
	}
	if seen[OrgSyncPhaseCreateUser] != 2 || seen[OrgSyncPhaseUpdateUser] != 2 {
		t.Errorf("unexpected user progress counts: %+v", seen)
	}
}

func TestSyncOrgDryRunAndApply(t *testing.T) {
	resetTestState()
	var writes int64
	var reads int64
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_DEPT_LIST:
			id, _ := strconv.Atoi(r.URL.Query().Get("id"))
			if id == 0 {
				m.writeEncrypted(w, model.DepartmentList{DeptList: []model.DepartmentInfo{
					{Id: 0, Name: "总部"}, {Id: 1, Name: "老部门", ParentId: 0},
				}})
				return
			}
			m.writeEncrypted(w, model.DepartmentList{DeptList: []model.DepartmentInfo{{Id: id, Name: "老部门", ParentId: 0}}})
		case API_PATH_DEPT_USERS_DETAIL:
			atomic.AddInt64(&reads, 1)
			m.writeEncrypted(w, model.DeptUserDetailList{UserList: []model.UserInfo{{UserId: "old-user", Name: "老用户", Dept: []int{1}}}})
		case API_PATH_DEPT_CREATE:
			atomic.AddInt64(&writes, 1)
			m.writeEncrypted(w, map[string]any{"id": 2})
		case API_PATH_DEPT_DELETE:
			atomic.AddInt64(&writes, 1)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		case API_PATH_USER_CREATE, API_PATH_USER_UPDATE, API_PATH_USER_BATCH_DELETE:
			atomic.AddInt64(&writes, 1)
			writeJSON(w, map[string]any{"errcode": 0, "errmsg": "ok"})
		default:
			t.Errorf("unexpected path %s", path)
		}
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	desired := &OrgSnapshot{
		Depts: []model.DepartmentInfo{{Id: 2, Name: "新部门", ParentId: 0}},
		Users: []model.UserInfo{{UserId: "new-user", Name: "新用户", Dept: []int{2}}},
	}

	// DryRun 只读不写
	diff, err := SyncOrg(context.Background(), c.Org(), desired, OrgSyncOptions{DryRun: true, Concurrency: 2})
	if err != nil {
		t.Fatalf("SyncOrg dry run: %v", err)
	}
	if diff.IsEmpty() || len(diff.DeptsToCreate) != 1 || len(diff.UsersToCreate) != 1 || len(diff.DeptsToDelete) != 1 || len(diff.UsersToDelete) != 1 {
		t.Fatalf("unexpected dry run diff: %s", diff.Summary())
	}
	if atomic.LoadInt64(&writes) != 0 {
		t.Fatalf("DryRun should not execute writes, writes=%d", atomic.LoadInt64(&writes))
	}
	if atomic.LoadInt64(&reads) == 0 {
		t.Fatal("DryRun should read snapshot")
	}

	// 实际执行
	var progress []OrgSyncProgress
	diff, err = SyncOrg(context.Background(), c.Org(), desired, OrgSyncOptions{
		Concurrency: 2,
		OnProgress:  func(p OrgSyncProgress) { progress = append(progress, p) },
	})
	if err != nil {
		t.Fatalf("SyncOrg apply: %v", err)
	}
	if diff.IsEmpty() {
		t.Fatal("expected non-empty diff")
	}
	// 写操作 4 次：dept create、dept delete、user create、user batch delete（读取用户列表不计入）
	if w := atomic.LoadInt64(&writes); w != 4 {
		t.Fatalf("write operations = %d, want 4", w)
	}
	foundDone := false
	for _, p := range progress {
		if p.Phase == OrgSyncPhaseDone {
			foundDone = true
		}
	}
	if !foundDone {
		t.Fatalf("missing done progress event: %+v", progress)
	}
}

func TestReplaceAllAndWait(t *testing.T) {
	resetTestState()
	var poll int64
	var m *mockAPI
	m = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_ORG_REPLACE_ALL:
			m.writeEncrypted(w, model.ReplaceAllResult{JobId: "job-1"})
		case API_PATH_GET_JOB_RESULT:
			if r.URL.Query().Get("jobId") != "job-1" {
				t.Errorf("jobId = %q", r.URL.Query().Get("jobId"))
			}
			n := atomic.AddInt64(&poll, 1)
			if n < 3 {
				m.writeEncrypted(w, model.JobResult{Type: CallbackEventOrgReplaceAll, Result: 1, Desc: "running"})
				return
			}
			m.writeEncrypted(w, model.JobResult{Type: CallbackEventOrgReplaceAll, Result: 3, Desc: "ok"})
		default:
			t.Errorf("unexpected path %s", path)
		}
	})
	c, err := NewClient(Config{
		Server: m.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var updates []*model.JobResult
	res, err := c.OrgReplace().ReplaceAllAndWait(context.Background(), model.ReplaceAllReq{
		UserList: []model.ReplaceAllUserInfo{{UserId: "u1", Name: "张三", Dept: []int{1}}},
	}, time.Millisecond, func(r *model.JobResult) {
		updates = append(updates, r)
	})
	if err != nil {
		t.Fatalf("ReplaceAllAndWait: %v", err)
	}
	if res == nil || res.Result != 3 {
		t.Fatalf("unexpected job result: %+v", res)
	}
	if len(updates) != 3 {
		t.Fatalf("progress callbacks = %d, want 3", len(updates))
	}

	// 失败任务返回错误
	var m2 *mockAPI
	m2 = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_ORG_REPLACE_ALL:
			m2.writeEncrypted(w, model.ReplaceAllResult{JobId: "job-2"})
		case API_PATH_GET_JOB_RESULT:
			m2.writeEncrypted(w, model.JobResult{Type: CallbackEventOrgReplaceAll, Result: 4, Desc: "数据非法"})
		}
	})
	c2, err := NewClient(Config{
		Server: m2.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	res2, err := c2.OrgReplace().ReplaceAllAndWait(context.Background(), model.ReplaceAllReq{}, time.Millisecond, nil)
	if err == nil || !strings.Contains(err.Error(), "数据非法") {
		t.Fatalf("expected job failure error, got res=%+v err=%v", res2, err)
	}

	// context 取消
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	var m3 *mockAPI
	m3 = newMockAPI(t, func(call int64, path, accessToken string, plaintext []byte, w http.ResponseWriter, r *http.Request) {
		switch path {
		case API_PATH_ORG_REPLACE_ALL:
			m3.writeEncrypted(w, model.ReplaceAllResult{JobId: "job-3"})
		case API_PATH_GET_JOB_RESULT:
			m3.writeEncrypted(w, model.JobResult{Type: CallbackEventOrgReplaceAll, Result: 1, Desc: "running"})
		}
	})
	c3, err := NewClient(Config{
		Server: m3.server.URL, Buin: testBuin, AppId: testAppID, EncodedAesKey: testAESKeyS,
		DisableRateLimit: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c3.Close()
	if _, err := c3.OrgReplace().ReplaceAllAndWait(ctx, model.ReplaceAllReq{}, 10*time.Millisecond, nil); err == nil {
		t.Fatal("expected context deadline error")
	}
}
