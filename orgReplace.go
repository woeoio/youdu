package youdu

import (
	"encoding/json"
	"fmt"
	"github.com/woeoio/youdu/model"
)

const (
	API_PATH_ORG_REPLACE_ALL string = "/cgi/org/replaceall"
	API_PATH_GET_JOB_RESULT  string = "/cgi/getjobresult"
)

// ReplaceAll 发起全量覆盖
// 全量覆盖会将部门和成员的所有数据一次性覆盖，覆盖完成后与请求数据保持一致
// 该接口立即返回 jobId，通过回调或查询接口得到同步结果
func (o *OrgReplace) ReplaceAll(data model.ReplaceAllReq) (string, error) {
	api := API_PATH_ORG_REPLACE_ALL

	resp, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, data)
	if err != nil {
		return "", err
	}

	var result model.ReplaceAllResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}

	return result.JobId, nil
}

// GetJobResult 获取全量覆盖结果
// 返回任务状态：1=进行中，2=已存在，3=成功完成，4=失败
func (o *OrgReplace) GetJobResult(jobId string) (*model.JobResult, error) {
	api := fmt.Sprintf("%s?jobId=%s", API_PATH_GET_JOB_RESULT, jobId)
	if jobId == "" {
		return nil, fmt.Errorf("jobId不能为空")
	}

	resp, err := Tools.ApiRequest(o.Server, o.Buin, o.AppId, o.EncodedAesKey, api, nil)
	if err != nil {
		return nil, err
	}

	var result model.JobResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
