// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetaTableDetailInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRealLoginUserUid(v string) *GetMetaTableDetailInfoRequest
	GetRealLoginUserUid() *string
	SetTableGuid(v string) *GetMetaTableDetailInfoRequest
	GetTableGuid() *string
	SetTid(v int64) *GetMetaTableDetailInfoRequest
	GetTid() *int64
}

type GetMetaTableDetailInfoRequest struct {
	// The user ID of the API caller.
	//
	// example:
	//
	// 12345
	RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
	// The GUID of the table in DMS.
	//
	// > - For a logical database, call the [ListLogicTables](https://help.aliyun.com/document_detail/141875.html) operation and set the ReturnGuid parameter to true.
	//
	// >
	//
	// > - For a physical database, call the [ListTables](https://help.aliyun.com/document_detail/141878.html) operation and set the ReturnGuid parameter to true.
	//
	// This parameter is required.
	//
	// example:
	//
	// IDB_L_9032.db-test.yuyang_test
	TableGuid *string `json:"TableGuid,omitempty" xml:"TableGuid,omitempty"`
	// The tenant ID.
	//
	// > You can find the tenant ID by hovering over your profile picture in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 123
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s GetMetaTableDetailInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMetaTableDetailInfoRequest) GoString() string {
	return s.String()
}

func (s *GetMetaTableDetailInfoRequest) GetRealLoginUserUid() *string {
	return s.RealLoginUserUid
}

func (s *GetMetaTableDetailInfoRequest) GetTableGuid() *string {
	return s.TableGuid
}

func (s *GetMetaTableDetailInfoRequest) GetTid() *int64 {
	return s.Tid
}

func (s *GetMetaTableDetailInfoRequest) SetRealLoginUserUid(v string) *GetMetaTableDetailInfoRequest {
	s.RealLoginUserUid = &v
	return s
}

func (s *GetMetaTableDetailInfoRequest) SetTableGuid(v string) *GetMetaTableDetailInfoRequest {
	s.TableGuid = &v
	return s
}

func (s *GetMetaTableDetailInfoRequest) SetTid(v int64) *GetMetaTableDetailInfoRequest {
	s.Tid = &v
	return s
}

func (s *GetMetaTableDetailInfoRequest) Validate() error {
	return dara.Validate(s)
}
