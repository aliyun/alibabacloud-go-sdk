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
	// The memory store details.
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
	// Saves long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The encryption mode and verified coverage of the current memory store.
	Encryption *CreateMemoryStoreResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The number of events. You can call GetMemoryStore to query this value.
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
	// The number of valid memories. You can call GetMemoryStore to query this value.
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
	// The name of the memory store. The name cannot be modified after creation.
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

func (s *CreateMemoryStoreResponseBodyData) GetMemoryCount() *int64 {
	return s.MemoryCount
}

func (s *CreateMemoryStoreResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *CreateMemoryStoreResponseBodyData) GetMemoryStoreName() *string {
	return s.MemoryStoreName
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
	return nil
}

type CreateMemoryStoreResponseBodyDataEncryption struct {
	// The version of the verified coverage list.
	//
	// example:
	//
	// memory-common-pool-memories-ots-v1
	CoverageVersion *string `json:"coverageVersion,omitempty" xml:"coverageVersion,omitempty"`
	// The authorization and availability status of the customer key. For the real-time status, refer to the details.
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
	// The encryption mode. NONE indicates that resource-level KMS encryption is not enabled. PLATFORM_MANAGED indicates platform-managed encryption. CUSTOMER_MANAGED indicates customer-managed encryption.
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// This field is omitted in NONE mode. OTS_BASE_TABLES indicates that independent base tables have passed verification. UNVERIFIED indicates that the coverage is pending verification.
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
