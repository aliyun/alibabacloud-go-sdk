// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMemoryStoresResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListMemoryStoresResponseBody
	GetCode() *string
	SetCustomerManagedEncryptionAvailable(v bool) *ListMemoryStoresResponseBody
	GetCustomerManagedEncryptionAvailable() *bool
	SetHttpStatusCode(v int32) *ListMemoryStoresResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListMemoryStoresResponseBodyItems) *ListMemoryStoresResponseBody
	GetItems() []*ListMemoryStoresResponseBodyItems
	SetMaxResults(v int32) *ListMemoryStoresResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListMemoryStoresResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListMemoryStoresResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMemoryStoresResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListMemoryStoresResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListMemoryStoresResponseBody
	GetTotalCount() *int64
}

type ListMemoryStoresResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Indicates whether the current workspace allows the creation of Memory V2 instances that use customer-managed keys.
	//
	// example:
	//
	// true
	CustomerManagedEncryptionAvailable *bool `json:"customerManagedEncryptionAvailable,omitempty" xml:"customerManagedEncryptionAvailable,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The list of MemoryStores.
	Items []*ListMemoryStoresResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of records per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The pagination token for the next page.
	//
	// example:
	//
	// eyJvZmZzZXQiOjEwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMemoryStoresResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryStoresResponseBody) GoString() string {
	return s.String()
}

func (s *ListMemoryStoresResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListMemoryStoresResponseBody) GetCustomerManagedEncryptionAvailable() *bool {
	return s.CustomerManagedEncryptionAvailable
}

func (s *ListMemoryStoresResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListMemoryStoresResponseBody) GetItems() []*ListMemoryStoresResponseBodyItems {
	return s.Items
}

func (s *ListMemoryStoresResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMemoryStoresResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListMemoryStoresResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMemoryStoresResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMemoryStoresResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListMemoryStoresResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMemoryStoresResponseBody) SetCode(v string) *ListMemoryStoresResponseBody {
	s.Code = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetCustomerManagedEncryptionAvailable(v bool) *ListMemoryStoresResponseBody {
	s.CustomerManagedEncryptionAvailable = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetHttpStatusCode(v int32) *ListMemoryStoresResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetItems(v []*ListMemoryStoresResponseBodyItems) *ListMemoryStoresResponseBody {
	s.Items = v
	return s
}

func (s *ListMemoryStoresResponseBody) SetMaxResults(v int32) *ListMemoryStoresResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetMessage(v string) *ListMemoryStoresResponseBody {
	s.Message = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetNextToken(v string) *ListMemoryStoresResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetRequestId(v string) *ListMemoryStoresResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetSuccess(v bool) *ListMemoryStoresResponseBody {
	s.Success = &v
	return s
}

func (s *ListMemoryStoresResponseBody) SetTotalCount(v int64) *ListMemoryStoresResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMemoryStoresResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMemoryStoresResponseBodyItems struct {
	// The creation time. The time is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description of the MemoryStore.
	//
	// example:
	//
	// Used to store long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The encryption mode and verified coverage of the current memory store.
	Encryption *ListMemoryStoresResponseBodyItemsEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The custom extraction instructions.
	//
	// example:
	//
	// Extract only long-term preferences explicitly expressed by the user
	ExtractInstructions *string `json:"extractInstructions,omitempty" xml:"extractInstructions,omitempty"`
	// The progress of historical backfill and incremental consumption when an SLS source is bound.
	ImportProgress *ListMemoryStoresResponseBodyItemsImportProgress `json:"importProgress,omitempty" xml:"importProgress,omitempty" type:"Struct"`
	// The MemoryStore ID.
	//
	// example:
	//
	// ms-2f5f9c5a8d0e4c3b
	MemoryStoreId *string `json:"memoryStoreId,omitempty" xml:"memoryStoreId,omitempty"`
	// The name of the MemoryStore. It cannot be modified after creation.
	//
	// example:
	//
	// customer-memory
	MemoryStoreName *string `json:"memoryStoreName,omitempty" xml:"memoryStoreName,omitempty"`
	// The automatic import source bound during creation. This field is returned only for memory stores configured with external imports.
	Source *ListMemoryStoresResponseBodyItemsSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
	// The lifecycle status of the MemoryStore.
	//
	// example:
	//
	// Ready
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The last updated time. The time is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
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

func (s ListMemoryStoresResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryStoresResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListMemoryStoresResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListMemoryStoresResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *ListMemoryStoresResponseBodyItems) GetEncryption() *ListMemoryStoresResponseBodyItemsEncryption {
	return s.Encryption
}

func (s *ListMemoryStoresResponseBodyItems) GetExtractInstructions() *string {
	return s.ExtractInstructions
}

func (s *ListMemoryStoresResponseBodyItems) GetImportProgress() *ListMemoryStoresResponseBodyItemsImportProgress {
	return s.ImportProgress
}

func (s *ListMemoryStoresResponseBodyItems) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *ListMemoryStoresResponseBodyItems) GetMemoryStoreName() *string {
	return s.MemoryStoreName
}

func (s *ListMemoryStoresResponseBodyItems) GetSource() *ListMemoryStoresResponseBodyItemsSource {
	return s.Source
}

func (s *ListMemoryStoresResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListMemoryStoresResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListMemoryStoresResponseBodyItems) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListMemoryStoresResponseBodyItems) SetCreatedAt(v string) *ListMemoryStoresResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetDescription(v string) *ListMemoryStoresResponseBodyItems {
	s.Description = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetEncryption(v *ListMemoryStoresResponseBodyItemsEncryption) *ListMemoryStoresResponseBodyItems {
	s.Encryption = v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetExtractInstructions(v string) *ListMemoryStoresResponseBodyItems {
	s.ExtractInstructions = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetImportProgress(v *ListMemoryStoresResponseBodyItemsImportProgress) *ListMemoryStoresResponseBodyItems {
	s.ImportProgress = v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetMemoryStoreId(v string) *ListMemoryStoresResponseBodyItems {
	s.MemoryStoreId = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetMemoryStoreName(v string) *ListMemoryStoresResponseBodyItems {
	s.MemoryStoreName = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetSource(v *ListMemoryStoresResponseBodyItemsSource) *ListMemoryStoresResponseBodyItems {
	s.Source = v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetStatus(v string) *ListMemoryStoresResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetUpdatedAt(v string) *ListMemoryStoresResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) SetWorkspaceId(v string) *ListMemoryStoresResponseBodyItems {
	s.WorkspaceId = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItems) Validate() error {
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

type ListMemoryStoresResponseBodyItemsEncryption struct {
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
	// The masked identifier of the customer-managed key.
	//
	// example:
	//
	// ****abcdef
	MaskedKeyId *string `json:"maskedKeyId,omitempty" xml:"maskedKeyId,omitempty"`
	// The encryption mode. Valid values: NONE (resource-level KMS encryption is disabled), PLATFORM_MANAGED (platform-managed), and CUSTOMER_MANAGED (customer-managed).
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

func (s ListMemoryStoresResponseBodyItemsEncryption) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryStoresResponseBodyItemsEncryption) GoString() string {
	return s.String()
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) GetMode() *string {
	return s.Mode
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) GetScope() *string {
	return s.Scope
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) SetCoverageVersion(v string) *ListMemoryStoresResponseBodyItemsEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) SetKeyStatus(v string) *ListMemoryStoresResponseBodyItemsEncryption {
	s.KeyStatus = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) SetMaskedKeyId(v string) *ListMemoryStoresResponseBodyItemsEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) SetMode(v string) *ListMemoryStoresResponseBodyItemsEncryption {
	s.Mode = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) SetScope(v string) *ListMemoryStoresResponseBodyItemsEncryption {
	s.Scope = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsEncryption) Validate() error {
	return dara.Validate(s)
}

type ListMemoryStoresResponseBodyItemsImportProgress struct {
	// PENDING indicates waiting for initialization. BACKFILLING indicates backfilling is in progress. FOLLOWING indicates that historical data has transitioned to incremental consumption. RETRYING indicates that a retry is in progress due to a dependency error.
	//
	// example:
	//
	// FOLLOWING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListMemoryStoresResponseBodyItemsImportProgress) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryStoresResponseBodyItemsImportProgress) GoString() string {
	return s.String()
}

func (s *ListMemoryStoresResponseBodyItemsImportProgress) GetStatus() *string {
	return s.Status
}

func (s *ListMemoryStoresResponseBodyItemsImportProgress) SetStatus(v string) *ListMemoryStoresResponseBodyItemsImportProgress {
	s.Status = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsImportProgress) Validate() error {
	return dara.Validate(s)
}

type ListMemoryStoresResponseBodyItemsSource struct {
	// Required when source is specified. Select the AgentLoop AgentSpace and trajectory filter conditions.
	Resource *ListMemoryStoresResponseBodyItemsSourceResource `json:"resource,omitempty" xml:"resource,omitempty" type:"Struct"`
	// Required when source is specified. Valid value: TRAJECTORY (imports AgentLoop trajectories).
	//
	// example:
	//
	// TRAJECTORY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListMemoryStoresResponseBodyItemsSource) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryStoresResponseBodyItemsSource) GoString() string {
	return s.String()
}

func (s *ListMemoryStoresResponseBodyItemsSource) GetResource() *ListMemoryStoresResponseBodyItemsSourceResource {
	return s.Resource
}

func (s *ListMemoryStoresResponseBodyItemsSource) GetType() *string {
	return s.Type
}

func (s *ListMemoryStoresResponseBodyItemsSource) SetResource(v *ListMemoryStoresResponseBodyItemsSourceResource) *ListMemoryStoresResponseBodyItemsSource {
	s.Resource = v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSource) SetType(v string) *ListMemoryStoresResponseBodyItemsSource {
	s.Type = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSource) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMemoryStoresResponseBodyItemsSourceResource struct {
	// Exact match for the primary agent name. If this parameter is omitted or an empty array is passed, all agents are imported.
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

func (s ListMemoryStoresResponseBodyItemsSourceResource) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryStoresResponseBodyItemsSourceResource) GoString() string {
	return s.String()
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) GetAgentIds() []*string {
	return s.AgentIds
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) GetBeginTime() *string {
	return s.BeginTime
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) GetMinStepCount() *int32 {
	return s.MinStepCount
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) SetAgentIds(v []*string) *ListMemoryStoresResponseBodyItemsSourceResource {
	s.AgentIds = v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) SetAgentNames(v []*string) *ListMemoryStoresResponseBodyItemsSourceResource {
	s.AgentNames = v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) SetAgentSpace(v string) *ListMemoryStoresResponseBodyItemsSourceResource {
	s.AgentSpace = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) SetBeginTime(v string) *ListMemoryStoresResponseBodyItemsSourceResource {
	s.BeginTime = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) SetMinStepCount(v int32) *ListMemoryStoresResponseBodyItemsSourceResource {
	s.MinStepCount = &v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) SetServiceNames(v []*string) *ListMemoryStoresResponseBodyItemsSourceResource {
	s.ServiceNames = v
	return s
}

func (s *ListMemoryStoresResponseBodyItemsSourceResource) Validate() error {
	return dara.Validate(s)
}
