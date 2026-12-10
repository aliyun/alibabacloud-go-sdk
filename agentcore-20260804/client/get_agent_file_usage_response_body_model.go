// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFileUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAgentFileUsageResponseBody
	GetCode() *string
	SetData(v *GetAgentFileUsageResponseBodyData) *GetAgentFileUsageResponseBody
	GetData() *GetAgentFileUsageResponseBodyData
	SetHttpStatusCode(v int32) *GetAgentFileUsageResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAgentFileUsageResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAgentFileUsageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAgentFileUsageResponseBody
	GetSuccess() *bool
}

type GetAgentFileUsageResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of querying the file space usage of the agent.
	Data *GetAgentFileUsageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The result description of the call.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to locate the call record.
	//
	// example:
	//
	// req-example
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetAgentFileUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileUsageResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentFileUsageResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAgentFileUsageResponseBody) GetData() *GetAgentFileUsageResponseBodyData {
	return s.Data
}

func (s *GetAgentFileUsageResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAgentFileUsageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAgentFileUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentFileUsageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAgentFileUsageResponseBody) SetCode(v string) *GetAgentFileUsageResponseBody {
	s.Code = &v
	return s
}

func (s *GetAgentFileUsageResponseBody) SetData(v *GetAgentFileUsageResponseBodyData) *GetAgentFileUsageResponseBody {
	s.Data = v
	return s
}

func (s *GetAgentFileUsageResponseBody) SetHttpStatusCode(v int32) *GetAgentFileUsageResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAgentFileUsageResponseBody) SetMessage(v string) *GetAgentFileUsageResponseBody {
	s.Message = &v
	return s
}

func (s *GetAgentFileUsageResponseBody) SetRequestId(v string) *GetAgentFileUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentFileUsageResponseBody) SetSuccess(v bool) *GetAgentFileUsageResponseBody {
	s.Success = &v
	return s
}

func (s *GetAgentFileUsageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentFileUsageResponseBodyData struct {
	// The list of operations allowed under the current capacity and availability state.
	AllowedActions []*string `json:"allowedActions,omitempty" xml:"allowedActions,omitempty" type:"Repeated"`
	// The number of available bytes for the current agent after deducting the total used and reserved bytes.
	//
	// example:
	//
	// 2000000000
	AvailableBytes *int64 `json:"availableBytes,omitempty" xml:"availableBytes,omitempty"`
	// The time when the capacity was last successfully checked, in RFC 3339 format.
	//
	// example:
	//
	// 2026-11-30T01:00:00Z
	LastCheckedAt *string `json:"lastCheckedAt,omitempty" xml:"lastCheckedAt,omitempty"`
	// The byte limit shared by the current agent.
	//
	// example:
	//
	// 10000000000
	LimitBytes *int64 `json:"limitBytes,omitempty" xml:"limitBytes,omitempty"`
	// The URL of the storage management page.
	//
	// example:
	//
	// https://console.example.invalid/storage
	ManageUrl *string `json:"manageUrl,omitempty" xml:"manageUrl,omitempty"`
	// The identifier of the capacity recheck, which can be used to match the recheck in subsequent usage queries.
	//
	// example:
	//
	// r1
	RefreshId *string `json:"refreshId,omitempty" xml:"refreshId,omitempty"`
	// The state of the latest capacity recheck.
	//
	// example:
	//
	// IDLE
	RefreshState *string `json:"refreshState,omitempty" xml:"refreshState,omitempty"`
	// The total number of reserved bytes across all file spaces of the current agent.
	//
	// example:
	//
	// 0
	ReservedBytes *int64 `json:"reservedBytes,omitempty" xml:"reservedBytes,omitempty"`
	// The number of bytes used in the currently selected space. This field is empty if the value is unknown.
	//
	// example:
	//
	// 256
	ScopeUsedBytes *int64 `json:"scopeUsedBytes,omitempty" xml:"scopeUsedBytes,omitempty"`
	// The capacity availability state of the current agent.
	//
	// example:
	//
	// NEAR
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The storage mode of the file space.
	//
	// example:
	//
	// PLATFORM
	StorageMode *string `json:"storageMode,omitempty" xml:"storageMode,omitempty"`
	// The total number of bytes used across all file spaces of the current agent.
	//
	// example:
	//
	// 8000000000
	UsedBytes *int64 `json:"usedBytes,omitempty" xml:"usedBytes,omitempty"`
}

func (s GetAgentFileUsageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileUsageResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAgentFileUsageResponseBodyData) GetAllowedActions() []*string {
	return s.AllowedActions
}

func (s *GetAgentFileUsageResponseBodyData) GetAvailableBytes() *int64 {
	return s.AvailableBytes
}

func (s *GetAgentFileUsageResponseBodyData) GetLastCheckedAt() *string {
	return s.LastCheckedAt
}

func (s *GetAgentFileUsageResponseBodyData) GetLimitBytes() *int64 {
	return s.LimitBytes
}

func (s *GetAgentFileUsageResponseBodyData) GetManageUrl() *string {
	return s.ManageUrl
}

func (s *GetAgentFileUsageResponseBodyData) GetRefreshId() *string {
	return s.RefreshId
}

func (s *GetAgentFileUsageResponseBodyData) GetRefreshState() *string {
	return s.RefreshState
}

func (s *GetAgentFileUsageResponseBodyData) GetReservedBytes() *int64 {
	return s.ReservedBytes
}

func (s *GetAgentFileUsageResponseBodyData) GetScopeUsedBytes() *int64 {
	return s.ScopeUsedBytes
}

func (s *GetAgentFileUsageResponseBodyData) GetState() *string {
	return s.State
}

func (s *GetAgentFileUsageResponseBodyData) GetStorageMode() *string {
	return s.StorageMode
}

func (s *GetAgentFileUsageResponseBodyData) GetUsedBytes() *int64 {
	return s.UsedBytes
}

func (s *GetAgentFileUsageResponseBodyData) SetAllowedActions(v []*string) *GetAgentFileUsageResponseBodyData {
	s.AllowedActions = v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetAvailableBytes(v int64) *GetAgentFileUsageResponseBodyData {
	s.AvailableBytes = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetLastCheckedAt(v string) *GetAgentFileUsageResponseBodyData {
	s.LastCheckedAt = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetLimitBytes(v int64) *GetAgentFileUsageResponseBodyData {
	s.LimitBytes = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetManageUrl(v string) *GetAgentFileUsageResponseBodyData {
	s.ManageUrl = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetRefreshId(v string) *GetAgentFileUsageResponseBodyData {
	s.RefreshId = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetRefreshState(v string) *GetAgentFileUsageResponseBodyData {
	s.RefreshState = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetReservedBytes(v int64) *GetAgentFileUsageResponseBodyData {
	s.ReservedBytes = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetScopeUsedBytes(v int64) *GetAgentFileUsageResponseBodyData {
	s.ScopeUsedBytes = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetState(v string) *GetAgentFileUsageResponseBodyData {
	s.State = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetStorageMode(v string) *GetAgentFileUsageResponseBodyData {
	s.StorageMode = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) SetUsedBytes(v int64) *GetAgentFileUsageResponseBodyData {
	s.UsedBytes = &v
	return s
}

func (s *GetAgentFileUsageResponseBodyData) Validate() error {
	return dara.Validate(s)
}
