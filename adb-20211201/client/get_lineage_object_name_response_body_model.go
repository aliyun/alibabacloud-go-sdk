// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageObjectNameResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetLineageObjectNameResponseBodyData) *GetLineageObjectNameResponseBody
	GetData() *GetLineageObjectNameResponseBodyData
	SetRequestId(v string) *GetLineageObjectNameResponseBody
	GetRequestId() *string
}

type GetLineageObjectNameResponseBody struct {
	// The canonical physical identifier and object type of the lineage object.
	Data *GetLineageObjectNameResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetLineageObjectNameResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLineageObjectNameResponseBody) GoString() string {
	return s.String()
}

func (s *GetLineageObjectNameResponseBody) GetData() *GetLineageObjectNameResponseBodyData {
	return s.Data
}

func (s *GetLineageObjectNameResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLineageObjectNameResponseBody) SetData(v *GetLineageObjectNameResponseBodyData) *GetLineageObjectNameResponseBody {
	s.Data = v
	return s
}

func (s *GetLineageObjectNameResponseBody) SetRequestId(v string) *GetLineageObjectNameResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLineageObjectNameResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLineageObjectNameResponseBodyData struct {
	// The canonical physical identifier of the lineage object, which can be used as the ObjectName parameter in the GetLineageEdges or GetLineageLogicalObject operation.
	//
	// example:
	//
	// TABLE_COLUMN.adb.123456.col_1
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The query granularity. A value of TABLE indicates a table or view, and a value of COLUMN indicates a column in a table or view.
	//
	// example:
	//
	// COLUMN
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
}

func (s GetLineageObjectNameResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetLineageObjectNameResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetLineageObjectNameResponseBodyData) GetObjectName() *string {
	return s.ObjectName
}

func (s *GetLineageObjectNameResponseBodyData) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetLineageObjectNameResponseBodyData) SetObjectName(v string) *GetLineageObjectNameResponseBodyData {
	s.ObjectName = &v
	return s
}

func (s *GetLineageObjectNameResponseBodyData) SetObjectType(v string) *GetLineageObjectNameResponseBodyData {
	s.ObjectType = &v
	return s
}

func (s *GetLineageObjectNameResponseBodyData) Validate() error {
	return dara.Validate(s)
}
