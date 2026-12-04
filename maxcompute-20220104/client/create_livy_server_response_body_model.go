// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLivyServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateLivyServerResponseBodyData) *CreateLivyServerResponseBody
	GetData() *CreateLivyServerResponseBodyData
	SetErrorCode(v string) *CreateLivyServerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateLivyServerResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateLivyServerResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateLivyServerResponseBody
	GetRequestId() *string
}

type CreateLivyServerResponseBody struct {
	// The information about the Livy server submitted for creation.
	Data *CreateLivyServerResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned if the API request fails.
	//
	// example:
	//
	// Bad Request
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned if the API request fails.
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

func (s CreateLivyServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateLivyServerResponseBody) GoString() string {
	return s.String()
}

func (s *CreateLivyServerResponseBody) GetData() *CreateLivyServerResponseBodyData {
	return s.Data
}

func (s *CreateLivyServerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateLivyServerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateLivyServerResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateLivyServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateLivyServerResponseBody) SetData(v *CreateLivyServerResponseBodyData) *CreateLivyServerResponseBody {
	s.Data = v
	return s
}

func (s *CreateLivyServerResponseBody) SetErrorCode(v string) *CreateLivyServerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateLivyServerResponseBody) SetErrorMsg(v string) *CreateLivyServerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateLivyServerResponseBody) SetHttpCode(v int32) *CreateLivyServerResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateLivyServerResponseBody) SetRequestId(v string) *CreateLivyServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateLivyServerResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateLivyServerResponseBodyData struct {
	// The JSON Web Token (JWT) used to access the Livy server. This field may be empty if the server has not generated a token. The example is a fictitious token.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.example-signature
	AccessToken *string `json:"accessToken,omitempty" xml:"accessToken,omitempty"`
	// The identifier of the compute cluster on which the Livy server runs. This field may be empty if the instance has not started.
	//
	// example:
	//
	// AT-120N
	Cluster *string `json:"cluster,omitempty" xml:"cluster,omitempty"`
	// The configuration of the Livy server. The value is a JSON object string where both the key and value of each item are strings.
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
	// The ID of the MaxCompute instance on which the Livy server runs. This field may be empty if the instance has not started.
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
	// The name of the compute quota defined in the legacy version. The create operation may not return this field. You can call GetLivyServer to query quotaNickName.
	//
	// example:
	//
	// spark_demo_quota
	Quota *string `json:"quota,omitempty" xml:"quota,omitempty"`
	// When the creation request is returned, the status is Waiting, which indicates that the server is waiting to start. Call GetLivyServer to query the subsequent status.
	//
	// example:
	//
	// Waiting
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
	// The account type of the user to which the Livy server belongs. A value of customer indicates an Alibaba Cloud account, sub indicates a RAM user, and AssumedRoleUser indicates a Security Token Service (STS) temporary identity.
	//
	// example:
	//
	// customer
	UserType *string `json:"userType,omitempty" xml:"userType,omitempty"`
}

func (s CreateLivyServerResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateLivyServerResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateLivyServerResponseBodyData) GetAccessToken() *string {
	return s.AccessToken
}

func (s *CreateLivyServerResponseBodyData) GetCluster() *string {
	return s.Cluster
}

func (s *CreateLivyServerResponseBodyData) GetConfig() *string {
	return s.Config
}

func (s *CreateLivyServerResponseBodyData) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateLivyServerResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *CreateLivyServerResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *CreateLivyServerResponseBodyData) GetInstId() *string {
	return s.InstId
}

func (s *CreateLivyServerResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateLivyServerResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateLivyServerResponseBodyData) GetQuota() *string {
	return s.Quota
}

func (s *CreateLivyServerResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateLivyServerResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateLivyServerResponseBodyData) GetUserId() *string {
	return s.UserId
}

func (s *CreateLivyServerResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *CreateLivyServerResponseBodyData) SetAccessToken(v string) *CreateLivyServerResponseBodyData {
	s.AccessToken = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetCluster(v string) *CreateLivyServerResponseBodyData {
	s.Cluster = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetConfig(v string) *CreateLivyServerResponseBodyData {
	s.Config = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetErrorMsg(v string) *CreateLivyServerResponseBodyData {
	s.ErrorMsg = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetGmtCreate(v string) *CreateLivyServerResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetGmtModified(v string) *CreateLivyServerResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetInstId(v string) *CreateLivyServerResponseBodyData {
	s.InstId = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetName(v string) *CreateLivyServerResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetProjectName(v string) *CreateLivyServerResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetQuota(v string) *CreateLivyServerResponseBodyData {
	s.Quota = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetStatus(v string) *CreateLivyServerResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetTenantId(v string) *CreateLivyServerResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetUserId(v string) *CreateLivyServerResponseBodyData {
	s.UserId = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) SetUserType(v string) *CreateLivyServerResponseBodyData {
	s.UserType = &v
	return s
}

func (s *CreateLivyServerResponseBodyData) Validate() error {
	return dara.Validate(s)
}
