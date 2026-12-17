// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppDatabaseRecordShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *UpdateAppDatabaseRecordShrinkRequest
	GetBizId() *string
	SetExpectedRevision(v int64) *UpdateAppDatabaseRecordShrinkRequest
	GetExpectedRevision() *int64
	SetId(v string) *UpdateAppDatabaseRecordShrinkRequest
	GetId() *string
	SetPatchShrink(v string) *UpdateAppDatabaseRecordShrinkRequest
	GetPatchShrink() *string
	SetTable(v string) *UpdateAppDatabaseRecordShrinkRequest
	GetTable() *string
}

type UpdateAppDatabaseRecordShrinkRequest struct {
	// The business ID of the destination site. Specify a site that the current account has permissions to manage and that is initialized with standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// Required when you modify a record with a version number. Use the revision returned when you read the record. If a version conflict occurs, re-read the record first.
	//
	// example:
	//
	// 2
	ExpectedRevision *int64 `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
	// The UUID of the destination record.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON payload for partially updating the record. The fields must be included in the write whitelist.
	PatchShrink *string `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The name of the site content table. Use lowercase letters for the table name. The valid values depend on the operation. For example, products represents products.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s UpdateAppDatabaseRecordShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppDatabaseRecordShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAppDatabaseRecordShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *UpdateAppDatabaseRecordShrinkRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *UpdateAppDatabaseRecordShrinkRequest) GetId() *string {
	return s.Id
}

func (s *UpdateAppDatabaseRecordShrinkRequest) GetPatchShrink() *string {
	return s.PatchShrink
}

func (s *UpdateAppDatabaseRecordShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *UpdateAppDatabaseRecordShrinkRequest) SetBizId(v string) *UpdateAppDatabaseRecordShrinkRequest {
	s.BizId = &v
	return s
}

func (s *UpdateAppDatabaseRecordShrinkRequest) SetExpectedRevision(v int64) *UpdateAppDatabaseRecordShrinkRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *UpdateAppDatabaseRecordShrinkRequest) SetId(v string) *UpdateAppDatabaseRecordShrinkRequest {
	s.Id = &v
	return s
}

func (s *UpdateAppDatabaseRecordShrinkRequest) SetPatchShrink(v string) *UpdateAppDatabaseRecordShrinkRequest {
	s.PatchShrink = &v
	return s
}

func (s *UpdateAppDatabaseRecordShrinkRequest) SetTable(v string) *UpdateAppDatabaseRecordShrinkRequest {
	s.Table = &v
	return s
}

func (s *UpdateAppDatabaseRecordShrinkRequest) Validate() error {
	return dara.Validate(s)
}
