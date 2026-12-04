// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSparkSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetSparkSessionResponseBodyData) *GetSparkSessionResponseBody
	GetData() *GetSparkSessionResponseBodyData
	SetErrorCode(v string) *GetSparkSessionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetSparkSessionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetSparkSessionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetSparkSessionResponseBody
	GetRequestId() *string
}

type GetSparkSessionResponseBody struct {
	// The creation ticket and the retrieved Livy server and Spark session information.
	Data *GetSparkSessionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetSparkSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSparkSessionResponseBody) GoString() string {
	return s.String()
}

func (s *GetSparkSessionResponseBody) GetData() *GetSparkSessionResponseBodyData {
	return s.Data
}

func (s *GetSparkSessionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetSparkSessionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetSparkSessionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetSparkSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSparkSessionResponseBody) SetData(v *GetSparkSessionResponseBodyData) *GetSparkSessionResponseBody {
	s.Data = v
	return s
}

func (s *GetSparkSessionResponseBody) SetErrorCode(v string) *GetSparkSessionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetSparkSessionResponseBody) SetErrorMsg(v string) *GetSparkSessionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetSparkSessionResponseBody) SetHttpCode(v int32) *GetSparkSessionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetSparkSessionResponseBody) SetRequestId(v string) *GetSparkSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSparkSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSparkSessionResponseBodyData struct {
	// The identifier of the computing cluster that runs the Livy server. This field may be empty if the instance has not been started.
	//
	// example:
	//
	// AT-120N
	Cluster *string `json:"cluster,omitempty" xml:"cluster,omitempty"`
	// The reason recorded when the creation fails.
	//
	// example:
	//
	// Livy server startup failed.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The time when the ticket was created.
	//
	// example:
	//
	// 2026-11-26T03:08:56Z
	GmtCreate *string `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// The time when the ticket was last updated.
	//
	// example:
	//
	// 2026-11-26T03:10:27Z
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The JSON Web Token (JWT) used to access the Livy server. This field may be empty if the server has not generated a token. The example shows a fictitious token.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.example-signature
	LivyAccessToken *string `json:"livyAccessToken,omitempty" xml:"livyAccessToken,omitempty"`
	// The Livy server configuration. The value is a JSON object string in which both the key and value of each item are strings.
	//
	// example:
	//
	// {"livy.server.spark.total.capacity":"50"}
	LivyConfig *string `json:"livyConfig,omitempty" xml:"livyConfig,omitempty"`
	// The ID of the MaxCompute instance that runs the Livy server. This field may be empty if the instance has not been started.
	//
	// example:
	//
	// 20261126030000000g001abcde
	LivyInstId *string `json:"livyInstId,omitempty" xml:"livyInstId,omitempty"`
	// The name of the associated Livy server.
	//
	// example:
	//
	// livy-demo
	LivyName *string `json:"livyName,omitempty" xml:"livyName,omitempty"`
	// The name of the MaxCompute computing quota used by the Livy server.
	//
	// example:
	//
	// spark_demo_quota
	LivyQuotaNickName *string `json:"livyQuotaNickName,omitempty" xml:"livyQuotaNickName,omitempty"`
	// The status of the associated Livy server. Valid values:
	//
	// - Waiting: Waiting to start.
	//
	// - Starting: Starting.
	//
	// - Running: Running.
	//
	// - Restarting: Restarting.
	//
	// - Terminating: Terminating.
	//
	// - Terminated: Terminated.
	//
	// - Failed: Failed.
	//
	// example:
	//
	// Running
	LivyStatus *string `json:"livyStatus,omitempty" xml:"livyStatus,omitempty"`
	// The name of the MaxCompute project to which the Livy server belongs.
	//
	// example:
	//
	// spark_demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The Spark session configuration retrieved from Livy, returned as a JSON object string.
	//
	// example:
	//
	// {"spark.executor.instances":"2"}
	SparkConfig *string `json:"sparkConfig,omitempty" xml:"sparkConfig,omitempty"`
	// The identifier of the Spark session in the associated Livy server. This field may be empty if the session has not been created.
	//
	// example:
	//
	// 0
	SparkId *string `json:"sparkId,omitempty" xml:"sparkId,omitempty"`
	// The type of the Spark session retrieved from Livy.
	//
	// example:
	//
	// pyspark
	SparkKind *string `json:"sparkKind,omitempty" xml:"sparkKind,omitempty"`
	// The running status of the Spark session retrieved from Livy. A value of idle indicates that the session is ready and idle.
	//
	// example:
	//
	// idle
	SparkState *string `json:"sparkState,omitempty" xml:"sparkState,omitempty"`
	// The asynchronous creation status. Valid values:
	//
	// - pending: The creation is in progress.
	//
	// - created: The creation is complete.
	//
	// - failed: The creation failed.
	//
	// example:
	//
	// created
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the MaxCompute tenant that submitted the creation request.
	//
	// example:
	//
	// 2000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The ticket ID of the creation request.
	//
	// example:
	//
	// 3f82546c-fc23-49cb-97b9-001d69cc5218
	TicketId *string `json:"ticketId,omitempty" xml:"ticketId,omitempty"`
	// The ID of the user that submitted the creation request.
	//
	// example:
	//
	// 1000000000000000
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The account type of the user to which the Livy server belongs. Valid values:
	//
	// - customer: Alibaba Cloud account.
	//
	// - sub: RAM user.
	//
	// - AssumedRoleUser: STS temporary identity.
	//
	// example:
	//
	// customer
	UserType *string `json:"userType,omitempty" xml:"userType,omitempty"`
}

func (s GetSparkSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSparkSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSparkSessionResponseBodyData) GetCluster() *string {
	return s.Cluster
}

func (s *GetSparkSessionResponseBodyData) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetSparkSessionResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetSparkSessionResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetSparkSessionResponseBodyData) GetLivyAccessToken() *string {
	return s.LivyAccessToken
}

func (s *GetSparkSessionResponseBodyData) GetLivyConfig() *string {
	return s.LivyConfig
}

func (s *GetSparkSessionResponseBodyData) GetLivyInstId() *string {
	return s.LivyInstId
}

func (s *GetSparkSessionResponseBodyData) GetLivyName() *string {
	return s.LivyName
}

func (s *GetSparkSessionResponseBodyData) GetLivyQuotaNickName() *string {
	return s.LivyQuotaNickName
}

func (s *GetSparkSessionResponseBodyData) GetLivyStatus() *string {
	return s.LivyStatus
}

func (s *GetSparkSessionResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetSparkSessionResponseBodyData) GetSparkConfig() *string {
	return s.SparkConfig
}

func (s *GetSparkSessionResponseBodyData) GetSparkId() *string {
	return s.SparkId
}

func (s *GetSparkSessionResponseBodyData) GetSparkKind() *string {
	return s.SparkKind
}

func (s *GetSparkSessionResponseBodyData) GetSparkState() *string {
	return s.SparkState
}

func (s *GetSparkSessionResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetSparkSessionResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSparkSessionResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *GetSparkSessionResponseBodyData) GetUserId() *string {
	return s.UserId
}

func (s *GetSparkSessionResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *GetSparkSessionResponseBodyData) SetCluster(v string) *GetSparkSessionResponseBodyData {
	s.Cluster = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetErrorMsg(v string) *GetSparkSessionResponseBodyData {
	s.ErrorMsg = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetGmtCreate(v string) *GetSparkSessionResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetGmtModified(v string) *GetSparkSessionResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetLivyAccessToken(v string) *GetSparkSessionResponseBodyData {
	s.LivyAccessToken = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetLivyConfig(v string) *GetSparkSessionResponseBodyData {
	s.LivyConfig = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetLivyInstId(v string) *GetSparkSessionResponseBodyData {
	s.LivyInstId = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetLivyName(v string) *GetSparkSessionResponseBodyData {
	s.LivyName = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetLivyQuotaNickName(v string) *GetSparkSessionResponseBodyData {
	s.LivyQuotaNickName = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetLivyStatus(v string) *GetSparkSessionResponseBodyData {
	s.LivyStatus = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetProjectName(v string) *GetSparkSessionResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetSparkConfig(v string) *GetSparkSessionResponseBodyData {
	s.SparkConfig = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetSparkId(v string) *GetSparkSessionResponseBodyData {
	s.SparkId = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetSparkKind(v string) *GetSparkSessionResponseBodyData {
	s.SparkKind = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetSparkState(v string) *GetSparkSessionResponseBodyData {
	s.SparkState = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetStatus(v string) *GetSparkSessionResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetTenantId(v string) *GetSparkSessionResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetTicketId(v string) *GetSparkSessionResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetUserId(v string) *GetSparkSessionResponseBodyData {
	s.UserId = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) SetUserType(v string) *GetSparkSessionResponseBodyData {
	s.UserType = &v
	return s
}

func (s *GetSparkSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
