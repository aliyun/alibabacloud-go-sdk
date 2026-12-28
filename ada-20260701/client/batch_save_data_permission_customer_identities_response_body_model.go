// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSaveDataPermissionCustomerIdentitiesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClearedCount(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponseBody
	GetClearedCount() *int32
	SetRequestId(v string) *BatchSaveDataPermissionCustomerIdentitiesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchSaveDataPermissionCustomerIdentitiesResponseBody
	GetSuccess() *bool
	SetSyncResult(v *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) *BatchSaveDataPermissionCustomerIdentitiesResponseBody
	GetSyncResult() *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult
	SetUnchangedCount(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponseBody
	GetUnchangedCount() *int32
	SetUpdatedCount(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponseBody
	GetUpdatedCount() *int32
}

type BatchSaveDataPermissionCustomerIdentitiesResponseBody struct {
	// The cleared count. The number of records for which the existing binding relationship was cleared in this request.
	//
	// example:
	//
	// 1
	ClearedCount *int32 `json:"ClearedCount,omitempty" xml:"ClearedCount,omitempty"`
	// The request ID. The unique identifier of the request, used to correlate the request with server logs.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The database synchronization result. The execution receipt for synchronizing the data to the managed identity mapping table of the current database after writing.
	//
	// example:
	//
	// {"Synced":true,"EngineUser":"ada_u_01j8example001","Error":""}
	SyncResult *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult `json:"SyncResult,omitempty" xml:"SyncResult,omitempty" type:"Struct"`
	// The unchanged count. The number of records that were skipped because the target value was the same as the original value in this request.
	//
	// example:
	//
	// 0
	UnchangedCount *int32 `json:"UnchangedCount,omitempty" xml:"UnchangedCount,omitempty"`
	// The updated count. The number of records for which the business system user ID was added or updated in this request.
	//
	// example:
	//
	// 2
	UpdatedCount *int32 `json:"UpdatedCount,omitempty" xml:"UpdatedCount,omitempty"`
}

func (s BatchSaveDataPermissionCustomerIdentitiesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchSaveDataPermissionCustomerIdentitiesResponseBody) GoString() string {
	return s.String()
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) GetClearedCount() *int32 {
	return s.ClearedCount
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) GetSyncResult() *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult {
	return s.SyncResult
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) GetUnchangedCount() *int32 {
	return s.UnchangedCount
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) GetUpdatedCount() *int32 {
	return s.UpdatedCount
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) SetClearedCount(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	s.ClearedCount = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) SetRequestId(v string) *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) SetSuccess(v bool) *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	s.Success = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) SetSyncResult(v *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	s.SyncResult = v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) SetUnchangedCount(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	s.UnchangedCount = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) SetUpdatedCount(v int32) *BatchSaveDataPermissionCustomerIdentitiesResponseBody {
	s.UpdatedCount = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBody) Validate() error {
	if s.SyncResult != nil {
		if err := s.SyncResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult struct {
	// The database execution account. The name of the database execution account involved in this synchronization. This can be an empty string during batch synchronization.
	//
	// example:
	//
	// ada_u_01j8example001
	EngineUser *string `json:"EngineUser,omitempty" xml:"EngineUser,omitempty"`
	// The synchronization failure summary. The desensitized diagnostic summary when synchronization fails. This is an empty string when synchronization is successful.
	//
	// example:
	//
	// connection timeout
	Error *string `json:"Error,omitempty" xml:"Error,omitempty"`
	// Indicates whether the data was successfully synchronized to the managed identity mapping table of the current database.
	//
	// example:
	//
	// true
	Synced *bool `json:"Synced,omitempty" xml:"Synced,omitempty"`
}

func (s BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) String() string {
	return dara.Prettify(s)
}

func (s BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) GoString() string {
	return s.String()
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) GetEngineUser() *string {
	return s.EngineUser
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) GetError() *string {
	return s.Error
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) GetSynced() *bool {
	return s.Synced
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) SetEngineUser(v string) *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult {
	s.EngineUser = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) SetError(v string) *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult {
	s.Error = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) SetSynced(v bool) *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult {
	s.Synced = &v
	return s
}

func (s *BatchSaveDataPermissionCustomerIdentitiesResponseBodySyncResult) Validate() error {
	return dara.Validate(s)
}
