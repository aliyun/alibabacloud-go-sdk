// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMemoryStoreResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetMemoryStoreResponseBody
	GetCode() *string
	SetData(v *GetMemoryStoreResponseBodyData) *GetMemoryStoreResponseBody
	GetData() *GetMemoryStoreResponseBodyData
	SetHttpStatusCode(v int32) *GetMemoryStoreResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetMemoryStoreResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetMemoryStoreResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMemoryStoreResponseBody
	GetSuccess() *bool
}

type GetMemoryStoreResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The MemoryStore details.
	Data *GetMemoryStoreResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetMemoryStoreResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryStoreResponseBody) GoString() string {
	return s.String()
}

func (s *GetMemoryStoreResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetMemoryStoreResponseBody) GetData() *GetMemoryStoreResponseBodyData {
	return s.Data
}

func (s *GetMemoryStoreResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetMemoryStoreResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetMemoryStoreResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMemoryStoreResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMemoryStoreResponseBody) SetCode(v string) *GetMemoryStoreResponseBody {
	s.Code = &v
	return s
}

func (s *GetMemoryStoreResponseBody) SetData(v *GetMemoryStoreResponseBodyData) *GetMemoryStoreResponseBody {
	s.Data = v
	return s
}

func (s *GetMemoryStoreResponseBody) SetHttpStatusCode(v int32) *GetMemoryStoreResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetMemoryStoreResponseBody) SetMessage(v string) *GetMemoryStoreResponseBody {
	s.Message = &v
	return s
}

func (s *GetMemoryStoreResponseBody) SetRequestId(v string) *GetMemoryStoreResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMemoryStoreResponseBody) SetSuccess(v bool) *GetMemoryStoreResponseBody {
	s.Success = &v
	return s
}

func (s *GetMemoryStoreResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMemoryStoreResponseBodyData struct {
	// The creation time. The time is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The MemoryStore description.
	//
	// example:
	//
	// Used to save long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The encryption mode and verified coverage of the current memory store.
	Encryption *GetMemoryStoreResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The number of events. You can query this by calling GetMemoryStore.
	//
	// example:
	//
	// 20
	EventCount *int64 `json:"eventCount,omitempty" xml:"eventCount,omitempty"`
	// The custom extraction instructions.
	//
	// example:
	//
	// Extract only long-term preferences explicitly expressed by the user
	ExtractInstructions *string `json:"extractInstructions,omitempty" xml:"extractInstructions,omitempty"`
	// The historical backfill and incremental consumption progress returned when an SLS source is bound.
	ImportProgress *GetMemoryStoreResponseBodyDataImportProgress `json:"importProgress,omitempty" xml:"importProgress,omitempty" type:"Struct"`
	// The number of valid memories. You can query this by calling GetMemoryStore.
	//
	// example:
	//
	// 10
	MemoryCount *int64 `json:"memoryCount,omitempty" xml:"memoryCount,omitempty"`
	// The MemoryStore ID.
	//
	// example:
	//
	// ms-2f5f9c5a8d0e4c3b
	MemoryStoreId *string `json:"memoryStoreId,omitempty" xml:"memoryStoreId,omitempty"`
	// The MemoryStore name. It cannot be modified after creation.
	//
	// example:
	//
	// customer-memory
	MemoryStoreName *string `json:"memoryStoreName,omitempty" xml:"memoryStoreName,omitempty"`
	// The automatic import source bound during creation. This field is returned only for memory spaces configured with external imports.
	Source *GetMemoryStoreResponseBodyDataSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
	// The lifecycle status of the MemoryStore.
	//
	// example:
	//
	// Ready
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The last update time. The time is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
	//
	// example:
	//
	// 2026-09-23T10:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The ID of the AgentCore workspace.
	//
	// example:
	//
	// ws-2f5f9c5a8d0e4c3b
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetMemoryStoreResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryStoreResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMemoryStoreResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetMemoryStoreResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetMemoryStoreResponseBodyData) GetEncryption() *GetMemoryStoreResponseBodyDataEncryption {
	return s.Encryption
}

func (s *GetMemoryStoreResponseBodyData) GetEventCount() *int64 {
	return s.EventCount
}

func (s *GetMemoryStoreResponseBodyData) GetExtractInstructions() *string {
	return s.ExtractInstructions
}

func (s *GetMemoryStoreResponseBodyData) GetImportProgress() *GetMemoryStoreResponseBodyDataImportProgress {
	return s.ImportProgress
}

func (s *GetMemoryStoreResponseBodyData) GetMemoryCount() *int64 {
	return s.MemoryCount
}

func (s *GetMemoryStoreResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *GetMemoryStoreResponseBodyData) GetMemoryStoreName() *string {
	return s.MemoryStoreName
}

func (s *GetMemoryStoreResponseBodyData) GetSource() *GetMemoryStoreResponseBodyDataSource {
	return s.Source
}

func (s *GetMemoryStoreResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetMemoryStoreResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetMemoryStoreResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetMemoryStoreResponseBodyData) SetCreatedAt(v string) *GetMemoryStoreResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetDescription(v string) *GetMemoryStoreResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetEncryption(v *GetMemoryStoreResponseBodyDataEncryption) *GetMemoryStoreResponseBodyData {
	s.Encryption = v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetEventCount(v int64) *GetMemoryStoreResponseBodyData {
	s.EventCount = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetExtractInstructions(v string) *GetMemoryStoreResponseBodyData {
	s.ExtractInstructions = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetImportProgress(v *GetMemoryStoreResponseBodyDataImportProgress) *GetMemoryStoreResponseBodyData {
	s.ImportProgress = v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetMemoryCount(v int64) *GetMemoryStoreResponseBodyData {
	s.MemoryCount = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetMemoryStoreId(v string) *GetMemoryStoreResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetMemoryStoreName(v string) *GetMemoryStoreResponseBodyData {
	s.MemoryStoreName = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetSource(v *GetMemoryStoreResponseBodyDataSource) *GetMemoryStoreResponseBodyData {
	s.Source = v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetStatus(v string) *GetMemoryStoreResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetUpdatedAt(v string) *GetMemoryStoreResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) SetWorkspaceId(v string) *GetMemoryStoreResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetMemoryStoreResponseBodyData) Validate() error {
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	if s.ImportProgress != nil {
		if err := s.ImportProgress.Validate(); err != nil {
			return err
		}
	}
	if s.Source != nil {
		if err := s.Source.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMemoryStoreResponseBodyDataEncryption struct {
	// The version of the verified coverage list.
	//
	// example:
	//
	// memory-common-pool-memories-ots-v1
	CoverageVersion *string `json:"coverageVersion,omitempty" xml:"coverageVersion,omitempty"`
	// The authorization and availability status of the customer key. Refer to the details for the real-time status.
	//
	// example:
	//
	// AVAILABLE
	KeyStatus *string `json:"keyStatus,omitempty" xml:"keyStatus,omitempty"`
	// The masked ID of the customer-managed key.
	//
	// example:
	//
	// ****abcdef
	MaskedKeyId *string `json:"maskedKeyId,omitempty" xml:"maskedKeyId,omitempty"`
	// The encryption mode. Valid values: NONE (resource-level KMS encryption is disabled), PLATFORM_MANAGED (platform-managed encryption), and CUSTOMER_MANAGED (customer-managed encryption).
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The verified coverage. This field is omitted in NONE mode. Valid values: OTS_BASE_TABLES (independent base tables are verified) and UNVERIFIED (coverage is pending verification).
	//
	// example:
	//
	// OTS_BASE_TABLES
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s GetMemoryStoreResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryStoreResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *GetMemoryStoreResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *GetMemoryStoreResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *GetMemoryStoreResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *GetMemoryStoreResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *GetMemoryStoreResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *GetMemoryStoreResponseBodyDataEncryption) SetCoverageVersion(v string) *GetMemoryStoreResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataEncryption) SetKeyStatus(v string) *GetMemoryStoreResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataEncryption) SetMaskedKeyId(v string) *GetMemoryStoreResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataEncryption) SetMode(v string) *GetMemoryStoreResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataEncryption) SetScope(v string) *GetMemoryStoreResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type GetMemoryStoreResponseBodyDataImportProgress struct {
	// The import phase. Valid values: PENDING (waiting for initialization), BACKFILLING (backfilling in progress), FOLLOWING (historical data has transitioned to incremental consumption), and RETRYING (retrying due to dependency errors).
	//
	// example:
	//
	// FOLLOWING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetMemoryStoreResponseBodyDataImportProgress) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryStoreResponseBodyDataImportProgress) GoString() string {
	return s.String()
}

func (s *GetMemoryStoreResponseBodyDataImportProgress) GetStatus() *string {
	return s.Status
}

func (s *GetMemoryStoreResponseBodyDataImportProgress) SetStatus(v string) *GetMemoryStoreResponseBodyDataImportProgress {
	s.Status = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataImportProgress) Validate() error {
	return dara.Validate(s)
}

type GetMemoryStoreResponseBodyDataSource struct {
	// Required when source is specified. Select the AgentLoop AgentSpace and trajectory filter conditions.
	Resource *GetMemoryStoreResponseBodyDataSourceResource `json:"resource,omitempty" xml:"resource,omitempty" type:"Struct"`
	// Required when source is specified. Valid values: TRAJECTORY (imports AgentLoop trajectories).
	//
	// example:
	//
	// TRAJECTORY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetMemoryStoreResponseBodyDataSource) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryStoreResponseBodyDataSource) GoString() string {
	return s.String()
}

func (s *GetMemoryStoreResponseBodyDataSource) GetResource() *GetMemoryStoreResponseBodyDataSourceResource {
	return s.Resource
}

func (s *GetMemoryStoreResponseBodyDataSource) GetType() *string {
	return s.Type
}

func (s *GetMemoryStoreResponseBodyDataSource) SetResource(v *GetMemoryStoreResponseBodyDataSourceResource) *GetMemoryStoreResponseBodyDataSource {
	s.Resource = v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSource) SetType(v string) *GetMemoryStoreResponseBodyDataSource {
	s.Type = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSource) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMemoryStoreResponseBodyDataSourceResource struct {
	// Exact match for the primary agent name. If this parameter is omitted or an empty array is passed, all agents are imported.
	AgentIds []*string `json:"agentIds,omitempty" xml:"agentIds,omitempty" type:"Repeated"`
	// Matches any agent name in the trajectory. If this parameter is omitted or an empty array is passed, all agents are matched.
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// Required when source is specified. Enter the name of the AgentLoop space to which the source belongs. It must be in the same region as the workspace to which the memory space belongs. The backend parses the trajectory storage location.
	//
	// example:
	//
	// support-demo
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// Read by trajectory reception time in ISO 8601 format. If this parameter is omitted, the import starts from the creation time of the memory space.
	//
	// example:
	//
	// 2026-12-02T06:00:00Z
	BeginTime *string `json:"beginTime,omitempty" xml:"beginTime,omitempty"`
	// A non-negative integer. If this parameter is omitted, no limit is applied.
	//
	// example:
	//
	// 3
	MinStepCount *int32 `json:"minStepCount,omitempty" xml:"minStepCount,omitempty"`
	// Matches any service name. A single asterisk at the end of the name is supported. If this parameter is omitted or an empty array is passed, all services are matched.
	ServiceNames []*string `json:"serviceNames,omitempty" xml:"serviceNames,omitempty" type:"Repeated"`
}

func (s GetMemoryStoreResponseBodyDataSourceResource) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryStoreResponseBodyDataSourceResource) GoString() string {
	return s.String()
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) GetAgentIds() []*string {
	return s.AgentIds
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) GetBeginTime() *string {
	return s.BeginTime
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) GetMinStepCount() *int32 {
	return s.MinStepCount
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) SetAgentIds(v []*string) *GetMemoryStoreResponseBodyDataSourceResource {
	s.AgentIds = v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) SetAgentNames(v []*string) *GetMemoryStoreResponseBodyDataSourceResource {
	s.AgentNames = v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) SetAgentSpace(v string) *GetMemoryStoreResponseBodyDataSourceResource {
	s.AgentSpace = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) SetBeginTime(v string) *GetMemoryStoreResponseBodyDataSourceResource {
	s.BeginTime = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) SetMinStepCount(v int32) *GetMemoryStoreResponseBodyDataSourceResource {
	s.MinStepCount = &v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) SetServiceNames(v []*string) *GetMemoryStoreResponseBodyDataSourceResource {
	s.ServiceNames = v
	return s
}

func (s *GetMemoryStoreResponseBodyDataSourceResource) Validate() error {
	return dara.Validate(s)
}
