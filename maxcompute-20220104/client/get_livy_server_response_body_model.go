// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLivyServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetLivyServerResponseBodyData) *GetLivyServerResponseBody
	GetData() *GetLivyServerResponseBodyData
	SetErrorCode(v string) *GetLivyServerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetLivyServerResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetLivyServerResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetLivyServerResponseBody
	GetRequestId() *string
}

type GetLivyServerResponseBody struct {
	// The running status and configuration of the specified Livy server.
	Data *GetLivyServerResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the API request fails.
	//
	// example:
	//
	// Bad Request
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the API request fails.
	//
	// example:
	//
	// Invalid request parameter.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the API request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 688003E1-D1B4-5468-957E-2FFB3AC8D79B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetLivyServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLivyServerResponseBody) GoString() string {
	return s.String()
}

func (s *GetLivyServerResponseBody) GetData() *GetLivyServerResponseBodyData {
	return s.Data
}

func (s *GetLivyServerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetLivyServerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetLivyServerResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetLivyServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLivyServerResponseBody) SetData(v *GetLivyServerResponseBodyData) *GetLivyServerResponseBody {
	s.Data = v
	return s
}

func (s *GetLivyServerResponseBody) SetErrorCode(v string) *GetLivyServerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetLivyServerResponseBody) SetErrorMsg(v string) *GetLivyServerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetLivyServerResponseBody) SetHttpCode(v int32) *GetLivyServerResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetLivyServerResponseBody) SetRequestId(v string) *GetLivyServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLivyServerResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLivyServerResponseBodyData struct {
	// The JWT used to access the Livy server. This value may be empty if the server has not generated a token. The example is a fictitious token.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.example-signature
	AccessToken *string `json:"accessToken,omitempty" xml:"accessToken,omitempty"`
	// The identifier of the computing cluster that runs the Livy server. This value may be empty if the instance has not been started.
	//
	// example:
	//
	// AT-120N
	Cluster *string `json:"cluster,omitempty" xml:"cluster,omitempty"`
	// The configuration of the Livy server. The value is a JSON object string, where the key and value of each item are strings.
	//
	// example:
	//
	// {"livy.server.spark.total.capacity":"50"}
	Config *string `json:"config,omitempty" xml:"config,omitempty"`
	// The reason recorded when the Livy server fails to run.
	//
	// example:
	//
	// Livy server startup failed.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The time when the Livy server was created.
	//
	// example:
	//
	// 2026-11-26T03:08:56Z
	GmtCreate *string `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// The time when the Livy server was last updated.
	//
	// example:
	//
	// 2026-11-26T03:10:27Z
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The ID of the MaxCompute instance that runs the Livy server. This value may be empty if the instance has not been started.
	//
	// example:
	//
	// 20261126030000000g001abcde
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// The name of the Livy server. The name is unique within the same user.
	//
	// example:
	//
	// livy-demo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The name of the MaxCompute project to which the Livy server belongs.
	//
	// example:
	//
	// spark_demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The name of the MaxCompute computing quota used by the Livy server.
	//
	// example:
	//
	// spark_demo_quota
	QuotaNickName *string `json:"quotaNickName,omitempty" xml:"quotaNickName,omitempty"`
	// The status of the Livy server. Valid values: Waiting (waiting to start), Starting (starting), Running (running), Restarting (restarting), Terminating (stopping), Terminated (stopped), and Failed (failed).
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the MaxCompute tenant to which the Livy server belongs.
	//
	// example:
	//
	// 2000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The ID of the user to which the Livy server belongs.
	//
	// example:
	//
	// 1000000000000000
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The account type of the user to which the Livy server belongs. A value of customer indicates an Alibaba Cloud account, sub indicates a RAM user, and AssumedRoleUser indicates an STS temporary identity.
	//
	// example:
	//
	// customer
	UserType *string `json:"userType,omitempty" xml:"userType,omitempty"`
}

func (s GetLivyServerResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetLivyServerResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetLivyServerResponseBodyData) GetAccessToken() *string {
	return s.AccessToken
}

func (s *GetLivyServerResponseBodyData) GetCluster() *string {
	return s.Cluster
}

func (s *GetLivyServerResponseBodyData) GetConfig() *string {
	return s.Config
}

func (s *GetLivyServerResponseBodyData) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetLivyServerResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetLivyServerResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetLivyServerResponseBodyData) GetInstId() *string {
	return s.InstId
}

func (s *GetLivyServerResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetLivyServerResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetLivyServerResponseBodyData) GetQuotaNickName() *string {
	return s.QuotaNickName
}

func (s *GetLivyServerResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetLivyServerResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetLivyServerResponseBodyData) GetUserId() *string {
	return s.UserId
}

func (s *GetLivyServerResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *GetLivyServerResponseBodyData) SetAccessToken(v string) *GetLivyServerResponseBodyData {
	s.AccessToken = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetCluster(v string) *GetLivyServerResponseBodyData {
	s.Cluster = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetConfig(v string) *GetLivyServerResponseBodyData {
	s.Config = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetErrorMsg(v string) *GetLivyServerResponseBodyData {
	s.ErrorMsg = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetGmtCreate(v string) *GetLivyServerResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetGmtModified(v string) *GetLivyServerResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetInstId(v string) *GetLivyServerResponseBodyData {
	s.InstId = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetName(v string) *GetLivyServerResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetProjectName(v string) *GetLivyServerResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetQuotaNickName(v string) *GetLivyServerResponseBodyData {
	s.QuotaNickName = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetStatus(v string) *GetLivyServerResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetTenantId(v string) *GetLivyServerResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetUserId(v string) *GetLivyServerResponseBodyData {
	s.UserId = &v
	return s
}

func (s *GetLivyServerResponseBodyData) SetUserType(v string) *GetLivyServerResponseBodyData {
	s.UserType = &v
	return s
}

func (s *GetLivyServerResponseBodyData) Validate() error {
	return dara.Validate(s)
}
