// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMemoryStoreResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateMemoryStoreResponseBody
	GetCode() *string
	SetData(v *CreateMemoryStoreResponseBodyData) *CreateMemoryStoreResponseBody
	GetData() *CreateMemoryStoreResponseBodyData
	SetHttpStatusCode(v int32) *CreateMemoryStoreResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateMemoryStoreResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateMemoryStoreResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateMemoryStoreResponseBody
	GetSuccess() *bool
}

type CreateMemoryStoreResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The MemoryStore details.
	Data *CreateMemoryStoreResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s CreateMemoryStoreResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreResponseBody) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateMemoryStoreResponseBody) GetData() *CreateMemoryStoreResponseBodyData {
	return s.Data
}

func (s *CreateMemoryStoreResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateMemoryStoreResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateMemoryStoreResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateMemoryStoreResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateMemoryStoreResponseBody) SetCode(v string) *CreateMemoryStoreResponseBody {
	s.Code = &v
	return s
}

func (s *CreateMemoryStoreResponseBody) SetData(v *CreateMemoryStoreResponseBodyData) *CreateMemoryStoreResponseBody {
	s.Data = v
	return s
}

func (s *CreateMemoryStoreResponseBody) SetHttpStatusCode(v int32) *CreateMemoryStoreResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateMemoryStoreResponseBody) SetMessage(v string) *CreateMemoryStoreResponseBody {
	s.Message = &v
	return s
}

func (s *CreateMemoryStoreResponseBody) SetRequestId(v string) *CreateMemoryStoreResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateMemoryStoreResponseBody) SetSuccess(v bool) *CreateMemoryStoreResponseBody {
	s.Success = &v
	return s
}

func (s *CreateMemoryStoreResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryStoreResponseBodyData struct {
	// The creation time. It is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The MemoryStore description.
	//
	// example:
	//
	// Used to store long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The data encryption settings.
	Encryption *CreateMemoryStoreResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The number of events.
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
	// The progress of historical backfill and incremental consumption. This field is returned when an SLS source is bound.
	ImportProgress *CreateMemoryStoreResponseBodyDataImportProgress `json:"importProgress,omitempty" xml:"importProgress,omitempty" type:"Struct"`
	// The number of valid memories.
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
	Source *CreateMemoryStoreResponseBodyDataSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
	// The lifecycle status of the MemoryStore.
	//
	// example:
	//
	// Ready
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The last updated time. It is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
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

func (s CreateMemoryStoreResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateMemoryStoreResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateMemoryStoreResponseBodyData) GetEncryption() *CreateMemoryStoreResponseBodyDataEncryption {
	return s.Encryption
}

func (s *CreateMemoryStoreResponseBodyData) GetEventCount() *int64 {
	return s.EventCount
}

func (s *CreateMemoryStoreResponseBodyData) GetExtractInstructions() *string {
	return s.ExtractInstructions
}

func (s *CreateMemoryStoreResponseBodyData) GetImportProgress() *CreateMemoryStoreResponseBodyDataImportProgress {
	return s.ImportProgress
}

func (s *CreateMemoryStoreResponseBodyData) GetMemoryCount() *int64 {
	return s.MemoryCount
}

func (s *CreateMemoryStoreResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *CreateMemoryStoreResponseBodyData) GetMemoryStoreName() *string {
	return s.MemoryStoreName
}

func (s *CreateMemoryStoreResponseBodyData) GetSource() *CreateMemoryStoreResponseBodyDataSource {
	return s.Source
}

func (s *CreateMemoryStoreResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateMemoryStoreResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateMemoryStoreResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateMemoryStoreResponseBodyData) SetCreatedAt(v string) *CreateMemoryStoreResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetDescription(v string) *CreateMemoryStoreResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetEncryption(v *CreateMemoryStoreResponseBodyDataEncryption) *CreateMemoryStoreResponseBodyData {
	s.Encryption = v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetEventCount(v int64) *CreateMemoryStoreResponseBodyData {
	s.EventCount = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetExtractInstructions(v string) *CreateMemoryStoreResponseBodyData {
	s.ExtractInstructions = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetImportProgress(v *CreateMemoryStoreResponseBodyDataImportProgress) *CreateMemoryStoreResponseBodyData {
	s.ImportProgress = v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetMemoryCount(v int64) *CreateMemoryStoreResponseBodyData {
	s.MemoryCount = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetMemoryStoreId(v string) *CreateMemoryStoreResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetMemoryStoreName(v string) *CreateMemoryStoreResponseBodyData {
	s.MemoryStoreName = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetSource(v *CreateMemoryStoreResponseBodyDataSource) *CreateMemoryStoreResponseBodyData {
	s.Source = v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetStatus(v string) *CreateMemoryStoreResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetUpdatedAt(v string) *CreateMemoryStoreResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) SetWorkspaceId(v string) *CreateMemoryStoreResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyData) Validate() error {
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

type CreateMemoryStoreResponseBodyDataEncryption struct {
	// The encryption coverage version.
	//
	// example:
	//
	// memory-common-pool-memories-ots-v1
	CoverageVersion *string `json:"coverageVersion,omitempty" xml:"coverageVersion,omitempty"`
	// The key usage status.
	//
	// example:
	//
	// AVAILABLE
	KeyStatus *string `json:"keyStatus,omitempty" xml:"keyStatus,omitempty"`
	// The masked key ID.
	//
	// example:
	//
	// ****abcdef
	MaskedKeyId *string `json:"maskedKeyId,omitempty" xml:"maskedKeyId,omitempty"`
	// The encryption mode.
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The verified coverage scope.
	//
	// example:
	//
	// OTS_BASE_TABLES
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s CreateMemoryStoreResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) SetCoverageVersion(v string) *CreateMemoryStoreResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) SetKeyStatus(v string) *CreateMemoryStoreResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) SetMaskedKeyId(v string) *CreateMemoryStoreResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) SetMode(v string) *CreateMemoryStoreResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) SetScope(v string) *CreateMemoryStoreResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}

type CreateMemoryStoreResponseBodyDataImportProgress struct {
	// The import phase. PENDING indicates that the system is waiting for initialization. BACKFILLING indicates that backfilling is in progress. FOLLOWING indicates that historical data has transitioned to incremental consumption. RETRYING indicates that the system is retrying due to dependency errors.
	//
	// example:
	//
	// FOLLOWING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s CreateMemoryStoreResponseBodyDataImportProgress) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreResponseBodyDataImportProgress) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreResponseBodyDataImportProgress) GetStatus() *string {
	return s.Status
}

func (s *CreateMemoryStoreResponseBodyDataImportProgress) SetStatus(v string) *CreateMemoryStoreResponseBodyDataImportProgress {
	s.Status = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataImportProgress) Validate() error {
	return dara.Validate(s)
}

type CreateMemoryStoreResponseBodyDataSource struct {
	// Required when source is specified. Select an AgentLoop AgentSpace and trajectory filter conditions.
	Resource *CreateMemoryStoreResponseBodyDataSourceResource `json:"resource,omitempty" xml:"resource,omitempty" type:"Struct"`
	// Required when source is specified. Set the value to TRAJECTORY, which indicates that AgentLoop trajectories are imported.
	//
	// example:
	//
	// TRAJECTORY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateMemoryStoreResponseBodyDataSource) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreResponseBodyDataSource) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreResponseBodyDataSource) GetResource() *CreateMemoryStoreResponseBodyDataSourceResource {
	return s.Resource
}

func (s *CreateMemoryStoreResponseBodyDataSource) GetType() *string {
	return s.Type
}

func (s *CreateMemoryStoreResponseBodyDataSource) SetResource(v *CreateMemoryStoreResponseBodyDataSourceResource) *CreateMemoryStoreResponseBodyDataSource {
	s.Resource = v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSource) SetType(v string) *CreateMemoryStoreResponseBodyDataSource {
	s.Type = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSource) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryStoreResponseBodyDataSourceResource struct {
	// The exact match for the primary agent name. If this parameter is omitted or an empty array is passed, all agents are imported.
	AgentIds []*string `json:"agentIds,omitempty" xml:"agentIds,omitempty" type:"Repeated"`
	// Matches any agent name in the trajectory. If this parameter is omitted or an empty array is passed, all agents are matched.
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// Required when source is specified. Enter the name of the AgentLoop space to which the source belongs. The space must be in the same region as the workspace to which the memory store belongs. The system resolves the trajectory storage location in the background.
	//
	// example:
	//
	// support-demo
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The start time for reading trajectories based on the trajectory reception time, in ISO 8601 format. If this parameter is omitted, the import starts from the creation time of the memory store.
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
	// Matches any service name. A trailing asterisk (*) is supported in the name. If this parameter is omitted or an empty array is passed, all services are matched.
	ServiceNames []*string `json:"serviceNames,omitempty" xml:"serviceNames,omitempty" type:"Repeated"`
}

func (s CreateMemoryStoreResponseBodyDataSourceResource) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreResponseBodyDataSourceResource) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) GetAgentIds() []*string {
	return s.AgentIds
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) GetBeginTime() *string {
	return s.BeginTime
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) GetMinStepCount() *int32 {
	return s.MinStepCount
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) SetAgentIds(v []*string) *CreateMemoryStoreResponseBodyDataSourceResource {
	s.AgentIds = v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) SetAgentNames(v []*string) *CreateMemoryStoreResponseBodyDataSourceResource {
	s.AgentNames = v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) SetAgentSpace(v string) *CreateMemoryStoreResponseBodyDataSourceResource {
	s.AgentSpace = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) SetBeginTime(v string) *CreateMemoryStoreResponseBodyDataSourceResource {
	s.BeginTime = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) SetMinStepCount(v int32) *CreateMemoryStoreResponseBodyDataSourceResource {
	s.MinStepCount = &v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) SetServiceNames(v []*string) *CreateMemoryStoreResponseBodyDataSourceResource {
	s.ServiceNames = v
	return s
}

func (s *CreateMemoryStoreResponseBodyDataSourceResource) Validate() error {
	return dara.Validate(s)
}
