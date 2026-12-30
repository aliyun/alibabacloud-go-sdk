// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageLogicalObjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetLineageLogicalObjectResponseBodyData) *GetLineageLogicalObjectResponseBody
	GetData() *GetLineageLogicalObjectResponseBodyData
	SetRequestId(v string) *GetLineageLogicalObjectResponseBody
	GetRequestId() *string
}

type GetLineageLogicalObjectResponseBody struct {
	// The current logical information of the lineage object. If no matching metadata is found, only the object type is returned and the other names are left empty.
	Data *GetLineageLogicalObjectResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetLineageLogicalObjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLineageLogicalObjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetLineageLogicalObjectResponseBody) GetData() *GetLineageLogicalObjectResponseBodyData {
	return s.Data
}

func (s *GetLineageLogicalObjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLineageLogicalObjectResponseBody) SetData(v *GetLineageLogicalObjectResponseBodyData) *GetLineageLogicalObjectResponseBody {
	s.Data = v
	return s
}

func (s *GetLineageLogicalObjectResponseBody) SetRequestId(v string) *GetLineageLogicalObjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLineageLogicalObjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLineageLogicalObjectResponseBodyData struct {
	// The name of the catalog to which the object belongs.
	//
	// example:
	//
	// adb
	Catalog *string `json:"Catalog,omitempty" xml:"Catalog,omitempty"`
	// The logical name of the column. This field is empty when a table or view is queried.
	//
	// example:
	//
	// order_id
	Column *string `json:"Column,omitempty" xml:"Column,omitempty"`
	// The object type. A value of TABLE indicates a table, TABLE_COLUMN indicates a column in a table, VIEW indicates a view, and VIEW_COLUMN indicates a column in a view.
	//
	// example:
	//
	// TABLE_COLUMN
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// The name of the database to which the object belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
	// The name of the table or view that corresponds to the object.
	//
	// example:
	//
	// orders
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s GetLineageLogicalObjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetLineageLogicalObjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetLineageLogicalObjectResponseBodyData) GetCatalog() *string {
	return s.Catalog
}

func (s *GetLineageLogicalObjectResponseBodyData) GetColumn() *string {
	return s.Column
}

func (s *GetLineageLogicalObjectResponseBodyData) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetLineageLogicalObjectResponseBodyData) GetSchema() *string {
	return s.Schema
}

func (s *GetLineageLogicalObjectResponseBodyData) GetTable() *string {
	return s.Table
}

func (s *GetLineageLogicalObjectResponseBodyData) SetCatalog(v string) *GetLineageLogicalObjectResponseBodyData {
	s.Catalog = &v
	return s
}

func (s *GetLineageLogicalObjectResponseBodyData) SetColumn(v string) *GetLineageLogicalObjectResponseBodyData {
	s.Column = &v
	return s
}

func (s *GetLineageLogicalObjectResponseBodyData) SetObjectType(v string) *GetLineageLogicalObjectResponseBodyData {
	s.ObjectType = &v
	return s
}

func (s *GetLineageLogicalObjectResponseBodyData) SetSchema(v string) *GetLineageLogicalObjectResponseBodyData {
	s.Schema = &v
	return s
}

func (s *GetLineageLogicalObjectResponseBodyData) SetTable(v string) *GetLineageLogicalObjectResponseBodyData {
	s.Table = &v
	return s
}

func (s *GetLineageLogicalObjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}
