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
	// The description of the MemoryStore.
	//
	// example:
	//
	// Used to store long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The encryption mode and verified coverage of the current memory store.
	Encryption *DeleteMemoryStoreResponseBodyDataEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The number of events, which can be queried by calling GetMemoryStore.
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
	// The number of valid memories, which can be queried by calling GetMemoryStore.
	//
	// example:
	//
	// 10
	MemoryCount *int64 `json:"memoryCount,omitempty" xml:"memoryCount,omitempty"`
	// The ID of the MemoryStore.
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
	// The ID of the AgentCore workspace.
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

func (s *DeleteMemoryStoreResponseBodyData) GetMemoryCount() *int64 {
	return s.MemoryCount
}

func (s *DeleteMemoryStoreResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *DeleteMemoryStoreResponseBodyData) GetMemoryStoreName() *string {
	return s.MemoryStoreName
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
	// The encryption mode. Valid values: NONE (resource-level KMS encryption is disabled), PLATFORM_MANAGED (platform-managed), and CUSTOMER_MANAGED (customer-managed).
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The verified coverage. This field is omitted in NONE mode. Valid values: OTS_BASE_TABLES (independent base tables have passed verification) and UNVERIFIED (coverage is pending verification).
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
