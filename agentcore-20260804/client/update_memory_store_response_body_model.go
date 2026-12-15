// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMemoryStoreResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateMemoryStoreResponseBody
	GetCode() *string
	SetData(v *UpdateMemoryStoreResponseBodyData) *UpdateMemoryStoreResponseBody
	GetData() *UpdateMemoryStoreResponseBodyData
	SetHttpStatusCode(v int32) *UpdateMemoryStoreResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateMemoryStoreResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateMemoryStoreResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateMemoryStoreResponseBody
	GetSuccess() *bool
}

type UpdateMemoryStoreResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The memory store details.
	Data *UpdateMemoryStoreResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s UpdateMemoryStoreResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryStoreResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateMemoryStoreResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateMemoryStoreResponseBody) GetData() *UpdateMemoryStoreResponseBodyData {
	return s.Data
}

func (s *UpdateMemoryStoreResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateMemoryStoreResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateMemoryStoreResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateMemoryStoreResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateMemoryStoreResponseBody) SetCode(v string) *UpdateMemoryStoreResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateMemoryStoreResponseBody) SetData(v *UpdateMemoryStoreResponseBodyData) *UpdateMemoryStoreResponseBody {
	s.Data = v
	return s
}

func (s *UpdateMemoryStoreResponseBody) SetHttpStatusCode(v int32) *UpdateMemoryStoreResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateMemoryStoreResponseBody) SetMessage(v string) *UpdateMemoryStoreResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateMemoryStoreResponseBody) SetRequestId(v string) *UpdateMemoryStoreResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateMemoryStoreResponseBody) SetSuccess(v bool) *UpdateMemoryStoreResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateMemoryStoreResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMemoryStoreResponseBodyData struct {
	// The creation time. The time is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description of the memory store.
	//
	// example:
	//
	// Used to save long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The encryption mode and verified coverage of the current memory store.
	Encryption *UpdateMemoryStoreResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The number of events. You can query this by calling the GetMemoryStore operation.
	//
	// example:
	//
	// 20
	EventCount *int64 `json:"eventCount,omitempty" xml:"eventCount,omitempty"`
	// Custom extraction instructions.
	//
	// example:
	//
	// Extract only long-term preferences explicitly expressed by the user
	ExtractInstructions *string `json:"extractInstructions,omitempty" xml:"extractInstructions,omitempty"`
	// The number of valid memories. You can query this by calling the GetMemoryStore operation.
	//
	// example:
	//
	// 10
	MemoryCount *int64 `json:"memoryCount,omitempty" xml:"memoryCount,omitempty"`
	// The ID of the memory store.
	//
	// example:
	//
	// ms-2f5f9c5a8d0e4c3b
	MemoryStoreId *string `json:"memoryStoreId,omitempty" xml:"memoryStoreId,omitempty"`
	// The name of the memory store. It cannot be modified after creation.
	//
	// example:
	//
	// customer-memory
	MemoryStoreName *string `json:"memoryStoreName,omitempty" xml:"memoryStoreName,omitempty"`
	// The lifecycle status of the memory store.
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

func (s UpdateMemoryStoreResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryStoreResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateMemoryStoreResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UpdateMemoryStoreResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *UpdateMemoryStoreResponseBodyData) GetEncryption() *UpdateMemoryStoreResponseBodyDataEncryption {
	return s.Encryption
}

func (s *UpdateMemoryStoreResponseBodyData) GetEventCount() *int64 {
	return s.EventCount
}

func (s *UpdateMemoryStoreResponseBodyData) GetExtractInstructions() *string {
	return s.ExtractInstructions
}

func (s *UpdateMemoryStoreResponseBodyData) GetMemoryCount() *int64 {
	return s.MemoryCount
}

func (s *UpdateMemoryStoreResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *UpdateMemoryStoreResponseBodyData) GetMemoryStoreName() *string {
	return s.MemoryStoreName
}

func (s *UpdateMemoryStoreResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateMemoryStoreResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateMemoryStoreResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateMemoryStoreResponseBodyData) SetCreatedAt(v string) *UpdateMemoryStoreResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetDescription(v string) *UpdateMemoryStoreResponseBodyData {
	s.Description = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetEncryption(v *UpdateMemoryStoreResponseBodyDataEncryption) *UpdateMemoryStoreResponseBodyData {
	s.Encryption = v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetEventCount(v int64) *UpdateMemoryStoreResponseBodyData {
	s.EventCount = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetExtractInstructions(v string) *UpdateMemoryStoreResponseBodyData {
	s.ExtractInstructions = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetMemoryCount(v int64) *UpdateMemoryStoreResponseBodyData {
	s.MemoryCount = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetMemoryStoreId(v string) *UpdateMemoryStoreResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetMemoryStoreName(v string) *UpdateMemoryStoreResponseBodyData {
	s.MemoryStoreName = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetStatus(v string) *UpdateMemoryStoreResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetUpdatedAt(v string) *UpdateMemoryStoreResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) SetWorkspaceId(v string) *UpdateMemoryStoreResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyData) Validate() error {
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMemoryStoreResponseBodyDataEncryption struct {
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

func (s UpdateMemoryStoreResponseBodyDataEncryption) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryStoreResponseBodyDataEncryption) GoString() string {
	return s.String()
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) GetCoverageVersion() *string {
	return s.CoverageVersion
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) GetKeyStatus() *string {
	return s.KeyStatus
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) GetMaskedKeyId() *string {
	return s.MaskedKeyId
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) GetMode() *string {
	return s.Mode
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) GetScope() *string {
	return s.Scope
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) SetCoverageVersion(v string) *UpdateMemoryStoreResponseBodyDataEncryption {
	s.CoverageVersion = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) SetKeyStatus(v string) *UpdateMemoryStoreResponseBodyDataEncryption {
	s.KeyStatus = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) SetMaskedKeyId(v string) *UpdateMemoryStoreResponseBodyDataEncryption {
	s.MaskedKeyId = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) SetMode(v string) *UpdateMemoryStoreResponseBodyDataEncryption {
	s.Mode = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) SetScope(v string) *UpdateMemoryStoreResponseBodyDataEncryption {
	s.Scope = &v
	return s
}

func (s *UpdateMemoryStoreResponseBodyDataEncryption) Validate() error {
	return dara.Validate(s)
}
