// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAppDatabaseRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteAppDatabaseRecordResponseBody
	GetCode() *string
	SetData(v *DeleteAppDatabaseRecordResponseBodyData) *DeleteAppDatabaseRecordResponseBody
	GetData() *DeleteAppDatabaseRecordResponseBodyData
	SetMessage(v string) *DeleteAppDatabaseRecordResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAppDatabaseRecordResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteAppDatabaseRecordResponseBody
	GetSuccess() *bool
}

type DeleteAppDatabaseRecordResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of soft deleting the site content record.
	Data *DeleteAppDatabaseRecordResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// No permission to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request. You can use this ID for troubleshooting.
	//
	// example:
	//
	// 2BF206B1-8ACB-48D1-9578-3BEF56881FC9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. For batch operations, also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteAppDatabaseRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAppDatabaseRecordResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAppDatabaseRecordResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAppDatabaseRecordResponseBody) GetData() *DeleteAppDatabaseRecordResponseBodyData {
	return s.Data
}

func (s *DeleteAppDatabaseRecordResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAppDatabaseRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAppDatabaseRecordResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteAppDatabaseRecordResponseBody) SetCode(v string) *DeleteAppDatabaseRecordResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBody) SetData(v *DeleteAppDatabaseRecordResponseBodyData) *DeleteAppDatabaseRecordResponseBody {
	s.Data = v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBody) SetMessage(v string) *DeleteAppDatabaseRecordResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBody) SetRequestId(v string) *DeleteAppDatabaseRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBody) SetSuccess(v bool) *DeleteAppDatabaseRecordResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteAppDatabaseRecordResponseBodyData struct {
	// Indicates whether the record was already soft-deleted before the request. Repeated deletions do not update the version or deletion time.
	//
	// example:
	//
	// false
	AlreadyDeleted *bool `json:"AlreadyDeleted,omitempty" xml:"AlreadyDeleted,omitempty"`
	// Indicates whether the soft delete operation is performed in the current request.
	//
	// example:
	//
	// true
	Deleted *bool `json:"Deleted,omitempty" xml:"Deleted,omitempty"`
	// The time when the record was first soft-deleted.
	//
	// example:
	//
	// 2026-12-15T08:30:20Z
	DeletedAt *string `json:"DeletedAt,omitempty" xml:"DeletedAt,omitempty"`
	// The UUID of the processed record.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The version number of the record after the operation is completed. You can use this version number for the next version check.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s DeleteAppDatabaseRecordResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteAppDatabaseRecordResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteAppDatabaseRecordResponseBodyData) GetAlreadyDeleted() *bool {
	return s.AlreadyDeleted
}

func (s *DeleteAppDatabaseRecordResponseBodyData) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeleteAppDatabaseRecordResponseBodyData) GetDeletedAt() *string {
	return s.DeletedAt
}

func (s *DeleteAppDatabaseRecordResponseBodyData) GetId() *string {
	return s.Id
}

func (s *DeleteAppDatabaseRecordResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *DeleteAppDatabaseRecordResponseBodyData) SetAlreadyDeleted(v bool) *DeleteAppDatabaseRecordResponseBodyData {
	s.AlreadyDeleted = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBodyData) SetDeleted(v bool) *DeleteAppDatabaseRecordResponseBodyData {
	s.Deleted = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBodyData) SetDeletedAt(v string) *DeleteAppDatabaseRecordResponseBodyData {
	s.DeletedAt = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBodyData) SetId(v string) *DeleteAppDatabaseRecordResponseBodyData {
	s.Id = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBodyData) SetRevision(v int64) *DeleteAppDatabaseRecordResponseBodyData {
	s.Revision = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponseBodyData) Validate() error {
	return dara.Validate(s)
}
