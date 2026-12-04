// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLivyServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListLivyServerResponseBodyData) *ListLivyServerResponseBody
	GetData() []*ListLivyServerResponseBodyData
	SetErrorCode(v string) *ListLivyServerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListLivyServerResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListLivyServerResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListLivyServerResponseBody
	GetRequestId() *string
}

type ListLivyServerResponseBody struct {
	// The list of Livy servers that meet the filter conditions.
	Data []*ListLivyServerResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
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

func (s ListLivyServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLivyServerResponseBody) GoString() string {
	return s.String()
}

func (s *ListLivyServerResponseBody) GetData() []*ListLivyServerResponseBodyData {
	return s.Data
}

func (s *ListLivyServerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListLivyServerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListLivyServerResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListLivyServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLivyServerResponseBody) SetData(v []*ListLivyServerResponseBodyData) *ListLivyServerResponseBody {
	s.Data = v
	return s
}

func (s *ListLivyServerResponseBody) SetErrorCode(v string) *ListLivyServerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListLivyServerResponseBody) SetErrorMsg(v string) *ListLivyServerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListLivyServerResponseBody) SetHttpCode(v int32) *ListLivyServerResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListLivyServerResponseBody) SetRequestId(v string) *ListLivyServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLivyServerResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLivyServerResponseBodyData struct {
	// The JSON Web Token (JWT) used to access the Livy server. This field may be empty if the server has not generated a token. The example shows a fictitious token.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.example-signature
	AccessToken *string `json:"accessToken,omitempty" xml:"accessToken,omitempty"`
	// The identifier of the compute cluster that runs the Livy server. This field may be empty if the instance is not started.
	//
	// example:
	//
	// AT-120N
	Cluster *string `json:"cluster,omitempty" xml:"cluster,omitempty"`
	// The configuration of the Livy server. The value is a JSON object string where both keys and values are strings.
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
	// The ID of the MaxCompute instance that runs the Livy server. This field may be empty if the instance is not started.
	//
	// example:
	//
	// 20261126030000000g001abcde
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// The name of the Livy server. The name is unique for each user.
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
	// The name of the MaxCompute compute quota used by the Livy server.
	//
	// example:
	//
	// spark_demo_quota
	QuotaNickName *string `json:"quotaNickName,omitempty" xml:"quotaNickName,omitempty"`
	// The status of the Livy server. Valid values: Waiting, Starting, Running, Restarting, Terminating, Terminated, and Failed.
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
	// The account type of the user to which the Livy server belongs. A value of customer indicates an Alibaba Cloud account. A value of sub indicates a RAM user. A value of AssumedRoleUser indicates an STS temporary identity.
	//
	// example:
	//
	// customer
	UserType *string `json:"userType,omitempty" xml:"userType,omitempty"`
}

func (s ListLivyServerResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListLivyServerResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListLivyServerResponseBodyData) GetAccessToken() *string {
	return s.AccessToken
}

func (s *ListLivyServerResponseBodyData) GetCluster() *string {
	return s.Cluster
}

func (s *ListLivyServerResponseBodyData) GetConfig() *string {
	return s.Config
}

func (s *ListLivyServerResponseBodyData) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListLivyServerResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListLivyServerResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListLivyServerResponseBodyData) GetInstId() *string {
	return s.InstId
}

func (s *ListLivyServerResponseBodyData) GetName() *string {
	return s.Name
}

func (s *ListLivyServerResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListLivyServerResponseBodyData) GetQuotaNickName() *string {
	return s.QuotaNickName
}

func (s *ListLivyServerResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *ListLivyServerResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *ListLivyServerResponseBodyData) GetUserId() *string {
	return s.UserId
}

func (s *ListLivyServerResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *ListLivyServerResponseBodyData) SetAccessToken(v string) *ListLivyServerResponseBodyData {
	s.AccessToken = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetCluster(v string) *ListLivyServerResponseBodyData {
	s.Cluster = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetConfig(v string) *ListLivyServerResponseBodyData {
	s.Config = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetErrorMsg(v string) *ListLivyServerResponseBodyData {
	s.ErrorMsg = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetGmtCreate(v string) *ListLivyServerResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetGmtModified(v string) *ListLivyServerResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetInstId(v string) *ListLivyServerResponseBodyData {
	s.InstId = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetName(v string) *ListLivyServerResponseBodyData {
	s.Name = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetProjectName(v string) *ListLivyServerResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetQuotaNickName(v string) *ListLivyServerResponseBodyData {
	s.QuotaNickName = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetStatus(v string) *ListLivyServerResponseBodyData {
	s.Status = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetTenantId(v string) *ListLivyServerResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetUserId(v string) *ListLivyServerResponseBodyData {
	s.UserId = &v
	return s
}

func (s *ListLivyServerResponseBodyData) SetUserType(v string) *ListLivyServerResponseBodyData {
	s.UserType = &v
	return s
}

func (s *ListLivyServerResponseBodyData) Validate() error {
	return dara.Validate(s)
}
