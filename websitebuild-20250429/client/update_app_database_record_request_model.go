// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppDatabaseRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *UpdateAppDatabaseRecordRequest
	GetBizId() *string
	SetExpectedRevision(v int64) *UpdateAppDatabaseRecordRequest
	GetExpectedRevision() *int64
	SetId(v string) *UpdateAppDatabaseRecordRequest
	GetId() *string
	SetPatch(v map[string]interface{}) *UpdateAppDatabaseRecordRequest
	GetPatch() map[string]interface{}
	SetTable(v string) *UpdateAppDatabaseRecordRequest
	GetTable() *string
}

type UpdateAppDatabaseRecordRequest struct {
	// The business ID of the target site. Specify a site that the current account has permissions to manage and that is initialized with standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// Required when modifying a record with a revision number. Use the revision returned when you read the record. If a version conflict occurs, re-read the record first.
	//
	// example:
	//
	// 2
	ExpectedRevision *int64 `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
	// The UUID of the target record.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// Contains only the writable columns that need to be modified. Fields that are not specified retain their original values.
	//
	// example:
	//
	// {"title":"Thickened recycled paper bag"}
	Patch map[string]interface{} `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The name of the site content table. Use a lowercase table name. The available options depend on the operation. For example, products represents products.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s UpdateAppDatabaseRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppDatabaseRecordRequest) GoString() string {
	return s.String()
}

func (s *UpdateAppDatabaseRecordRequest) GetBizId() *string {
	return s.BizId
}

func (s *UpdateAppDatabaseRecordRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *UpdateAppDatabaseRecordRequest) GetId() *string {
	return s.Id
}

func (s *UpdateAppDatabaseRecordRequest) GetPatch() map[string]interface{} {
	return s.Patch
}

func (s *UpdateAppDatabaseRecordRequest) GetTable() *string {
	return s.Table
}

func (s *UpdateAppDatabaseRecordRequest) SetBizId(v string) *UpdateAppDatabaseRecordRequest {
	s.BizId = &v
	return s
}

func (s *UpdateAppDatabaseRecordRequest) SetExpectedRevision(v int64) *UpdateAppDatabaseRecordRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *UpdateAppDatabaseRecordRequest) SetId(v string) *UpdateAppDatabaseRecordRequest {
	s.Id = &v
	return s
}

func (s *UpdateAppDatabaseRecordRequest) SetPatch(v map[string]interface{}) *UpdateAppDatabaseRecordRequest {
	s.Patch = v
	return s
}

func (s *UpdateAppDatabaseRecordRequest) SetTable(v string) *UpdateAppDatabaseRecordRequest {
	s.Table = &v
	return s
}

func (s *UpdateAppDatabaseRecordRequest) Validate() error {
	return dara.Validate(s)
}
