// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMemoryStoreResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteMemoryStoreResponseBody
	GetCode() *string
	SetData(v *DeleteMemoryStoreResponseBodyData) *DeleteMemoryStoreResponseBody
	GetData() *DeleteMemoryStoreResponseBodyData
	SetHttpStatusCode(v int32) *DeleteMemoryStoreResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteMemoryStoreResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteMemoryStoreResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteMemoryStoreResponseBody
	GetSuccess() *bool
}

type DeleteMemoryStoreResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The MemoryStore details.
	Data *DeleteMemoryStoreResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s DeleteMemoryStoreResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteMemoryStoreResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteMemoryStoreResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteMemoryStoreResponseBody) GetData() *DeleteMemoryStoreResponseBodyData {
	return s.Data
}

func (s *DeleteMemoryStoreResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteMemoryStoreResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteMemoryStoreResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteMemoryStoreResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteMemoryStoreResponseBody) SetCode(v string) *DeleteMemoryStoreResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteMemoryStoreResponseBody) SetData(v *DeleteMemoryStoreResponseBodyData) *DeleteMemoryStoreResponseBody {
	s.Data = v
	return s
}

func (s *DeleteMemoryStoreResponseBody) SetHttpStatusCode(v int32) *DeleteMemoryStoreResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteMemoryStoreResponseBody) SetMessage(v string) *DeleteMemoryStoreResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteMemoryStoreResponseBody) SetRequestId(v string) *DeleteMemoryStoreResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteMemoryStoreResponseBody) SetSuccess(v bool) *DeleteMemoryStoreResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteMemoryStoreResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteMemoryStoreResponseBodyData struct {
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
	Encryption *DeleteMemoryStoreResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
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
	// The progress of historical backfill and incremental consumption returned when an SLS source is bound.
	ImportProgress *DeleteMemoryStoreResponseBodyDataImportProgress `json:"importProgress,omitempty" xml:"importProgress,omitempty" type:"Struct"`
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
	// The automatic import source bound during creation. This field is returned only for memory stores configured with external imports.
	Source *DeleteMemoryStoreResponseBodyDataSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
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
	// The AgentCore workspace ID.
	//
	// example:
	//
	// ws-2f5f9c5a8d0e4c3b
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s DeleteMemoryStoreResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteMemoryStoreResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteMemoryStoreResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *DeleteMemoryStoreResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DeleteMemoryStoreResponseBodyData) GetEncryption() *DeleteMemoryStoreResponseBodyDataEncryption {
	return s.Encryption
}

func (s *DeleteMemoryStoreResponseBodyData) GetEventCount() *int64 {
	return s.EventCount
}

func (s *DeleteMemoryStoreResponseBodyData) GetExtractInstructions() *string {
	return s.ExtractInstructions
}

func (s *DeleteMemoryStoreResponseBodyData) GetImportProgress() *DeleteMemoryStoreResponseBodyDataImportProgress {
	return s.ImportProgress
}

func (s *DeleteMemoryStoreResponseBodyData) GetMemoryCount() *int64 {
	return s.MemoryCount
}

func (s *DeleteMemoryStoreResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *DeleteMemoryStoreResponseBodyData) GetMemoryStoreName() *string {
	return s.MemoryStoreName
}

func (s *DeleteMemoryStoreResponseBodyData) GetSource() *DeleteMemoryStoreResponseBodyDataSource {
	return s.Source
}

func (s *DeleteMemoryStoreResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DeleteMemoryStoreResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *DeleteMemoryStoreResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DeleteMemoryStoreResponseBodyData) SetCreatedAt(v string) *DeleteMemoryStoreResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetDescription(v string) *DeleteMemoryStoreResponseBodyData {
	s.Description = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetEncryption(v *DeleteMemoryStoreResponseBodyDataEncryption) *DeleteMemoryStoreResponseBodyData {
	s.Encryption = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetEventCount(v int64) *DeleteMemoryStoreResponseBodyData {
	s.EventCount = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetExtractInstructions(v string) *DeleteMemoryStoreResponseBodyData {
	s.ExtractInstructions = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetImportProgress(v *DeleteMemoryStoreResponseBodyDataImportProgress) *DeleteMemoryStoreResponseBodyData {
	s.ImportProgress = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetMemoryCount(v int64) *DeleteMemoryStoreResponseBodyData {
	s.MemoryCount = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetMemoryStoreId(v string) *DeleteMemoryStoreResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetMemoryStoreName(v string) *DeleteMemoryStoreResponseBodyData {
	s.MemoryStoreName = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetSource(v *DeleteMemoryStoreResponseBodyDataSource) *DeleteMemoryStoreResponseBodyData {
	s.Source = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetStatus(v string) *DeleteMemoryStoreResponseBodyData {
	s.Status = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetUpdatedAt(v string) *DeleteMemoryStoreResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) SetWorkspaceId(v string) *DeleteMemoryStoreResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyData) Validate() error {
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

type DeleteMemoryStoreResponseBodyDataEncryption struct {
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
	// The encryption mode. Valid values:
	//
	// - NONE: Resource-level KMS encryption is disabled.
	//
	// - PLATFORM_MANAGED: Platform-managed.
	//
	// - CUSTOMER_MANAGED: Customer-managed.
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The verified coverage. This field is omitted in NONE mode. Valid values:
	//
	// - OTS_BASE_TABLES: Independent base tables are verified.
	//
	// - UNVERIFIED: Coverage is pending verification.
	//
	// example:
	//
	// OTS_BASE_TABLES
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s DeleteMemoryStoreResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s DeleteMemoryStoreResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) SetCoverageVersion(v string) *DeleteMemoryStoreResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) SetKeyStatus(v string) *DeleteMemoryStoreResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) SetMaskedKeyId(v string) *DeleteMemoryStoreResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) SetMode(v string) *DeleteMemoryStoreResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) SetScope(v string) *DeleteMemoryStoreResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type DeleteMemoryStoreResponseBodyDataImportProgress struct {
	// The import phase. Valid values:
	//
	// - PENDING: Waiting for initialization.
	//
	// - BACKFILLING: Backfilling in progress.
	//
	// - FOLLOWING: Historical data has been transferred to incremental consumption.
	//
	// - RETRYING: Retrying due to dependency errors.
	//
	// example:
	//
	// FOLLOWING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s DeleteMemoryStoreResponseBodyDataImportProgress) String() string {
	return dara.Prettify(s)
}

func (s DeleteMemoryStoreResponseBodyDataImportProgress) GoString() string {
	return s.String()
}

func (s *DeleteMemoryStoreResponseBodyDataImportProgress) GetStatus() *string {
	return s.Status
}

func (s *DeleteMemoryStoreResponseBodyDataImportProgress) SetStatus(v string) *DeleteMemoryStoreResponseBodyDataImportProgress {
	s.Status = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataImportProgress) Validate() error {
	return dara.Validate(s)
}

type DeleteMemoryStoreResponseBodyDataSource struct {
	// Required when source is specified. Select the AgentLoop AgentSpace and trajectory filter conditions.
	Resource *DeleteMemoryStoreResponseBodyDataSourceResource `json:"resource,omitempty" xml:"resource,omitempty" type:"Struct"`
	// Required when source is specified. Valid values: TRAJECTORY (imports AgentLoop trajectories).
	//
	// example:
	//
	// TRAJECTORY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s DeleteMemoryStoreResponseBodyDataSource) String() string {
	return dara.Prettify(s)
}

func (s DeleteMemoryStoreResponseBodyDataSource) GoString() string {
	return s.String()
}

func (s *DeleteMemoryStoreResponseBodyDataSource) GetResource() *DeleteMemoryStoreResponseBodyDataSourceResource {
	return s.Resource
}

func (s *DeleteMemoryStoreResponseBodyDataSource) GetType() *string {
	return s.Type
}

func (s *DeleteMemoryStoreResponseBodyDataSource) SetResource(v *DeleteMemoryStoreResponseBodyDataSourceResource) *DeleteMemoryStoreResponseBodyDataSource {
	s.Resource = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSource) SetType(v string) *DeleteMemoryStoreResponseBodyDataSource {
	s.Type = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSource) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteMemoryStoreResponseBodyDataSourceResource struct {
	// Specifies an exact match for the primary agent name. If this parameter is omitted or an empty array is passed, all agents are imported.
	AgentIds []*string `json:"agentIds,omitempty" xml:"agentIds,omitempty" type:"Repeated"`
	// Matches any agent name in the trajectory. If this parameter is omitted or an empty array is passed, all agents are matched.
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// Required when source is specified. Enter the name of the AgentLoop space to which the source belongs. It must be in the same region as the workspace to which the memory store belongs. The backend parses the trajectory storage location.
	//
	// example:
	//
	// support-demo
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// Read by trajectory reception time in ISO 8601 format. If this parameter is omitted, the import starts from the creation time of the memory store.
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

func (s DeleteMemoryStoreResponseBodyDataSourceResource) String() string {
	return dara.Prettify(s)
}

func (s DeleteMemoryStoreResponseBodyDataSourceResource) GoString() string {
	return s.String()
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) GetAgentIds() []*string {
	return s.AgentIds
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) GetBeginTime() *string {
	return s.BeginTime
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) GetMinStepCount() *int32 {
	return s.MinStepCount
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) SetAgentIds(v []*string) *DeleteMemoryStoreResponseBodyDataSourceResource {
	s.AgentIds = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) SetAgentNames(v []*string) *DeleteMemoryStoreResponseBodyDataSourceResource {
	s.AgentNames = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) SetAgentSpace(v string) *DeleteMemoryStoreResponseBodyDataSourceResource {
	s.AgentSpace = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) SetBeginTime(v string) *DeleteMemoryStoreResponseBodyDataSourceResource {
	s.BeginTime = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) SetMinStepCount(v int32) *DeleteMemoryStoreResponseBodyDataSourceResource {
	s.MinStepCount = &v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) SetServiceNames(v []*string) *DeleteMemoryStoreResponseBodyDataSourceResource {
	s.ServiceNames = v
	return s
}

func (s *DeleteMemoryStoreResponseBodyDataSourceResource) Validate() error {
	return dara.Validate(s)
}
