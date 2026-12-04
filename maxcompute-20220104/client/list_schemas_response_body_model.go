// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSchemasResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListSchemasResponseBodyData) *ListSchemasResponseBody
	GetData() *ListSchemasResponseBodyData
	SetRequestId(v string) *ListSchemasResponseBody
	GetRequestId() *string
}

type ListSchemasResponseBody struct {
	// The list of schemas on the current page and the pagination information.
	Data *ListSchemasResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListSchemasResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSchemasResponseBody) GoString() string {
	return s.String()
}

func (s *ListSchemasResponseBody) GetData() *ListSchemasResponseBodyData {
	return s.Data
}

func (s *ListSchemasResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSchemasResponseBody) SetData(v *ListSchemasResponseBodyData) *ListSchemasResponseBody {
	s.Data = v
	return s
}

func (s *ListSchemasResponseBody) SetRequestId(v string) *ListSchemasResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSchemasResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSchemasResponseBodyData struct {
	// The pagination cursor for the next page. An empty value indicates that there are no more pages for the current query.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The number of entries returned on the current page.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The list of schemas on the current page.
	Schemas []*ListSchemasResponseBodyDataSchemas `json:"schemas,omitempty" xml:"schemas,omitempty" type:"Repeated"`
}

func (s ListSchemasResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSchemasResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSchemasResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListSchemasResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListSchemasResponseBodyData) GetSchemas() []*ListSchemasResponseBodyDataSchemas {
	return s.Schemas
}

func (s *ListSchemasResponseBodyData) SetMarker(v string) *ListSchemasResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListSchemasResponseBodyData) SetMaxItem(v int32) *ListSchemasResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListSchemasResponseBodyData) SetSchemas(v []*ListSchemasResponseBodyDataSchemas) *ListSchemasResponseBodyData {
	s.Schemas = v
	return s
}

func (s *ListSchemasResponseBodyData) Validate() error {
	if s.Schemas != nil {
		for _, item := range s.Schemas {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSchemasResponseBodyDataSchemas struct {
	// The comment of the schema.
	//
	// example:
	//
	// Schema containing sample data
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The creation time of the schema. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreationTime *int64 `json:"creationTime,omitempty" xml:"creationTime,omitempty"`
	// The last modification time of the schema. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	ModifiedTime *int64 `json:"modifiedTime,omitempty" xml:"modifiedTime,omitempty"`
	// The name of the schema.
	//
	// example:
	//
	// example_schema
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The account identifier of the object owner.
	//
	// example:
	//
	// 1234567890123456
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The name of the target MaxCompute project.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The type of the schema.
	//
	// example:
	//
	// MANAGED
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListSchemasResponseBodyDataSchemas) String() string {
	return dara.Prettify(s)
}

func (s ListSchemasResponseBodyDataSchemas) GoString() string {
	return s.String()
}

func (s *ListSchemasResponseBodyDataSchemas) GetComment() *string {
	return s.Comment
}

func (s *ListSchemasResponseBodyDataSchemas) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *ListSchemasResponseBodyDataSchemas) GetModifiedTime() *int64 {
	return s.ModifiedTime
}

func (s *ListSchemasResponseBodyDataSchemas) GetName() *string {
	return s.Name
}

func (s *ListSchemasResponseBodyDataSchemas) GetOwner() *string {
	return s.Owner
}

func (s *ListSchemasResponseBodyDataSchemas) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListSchemasResponseBodyDataSchemas) GetType() *string {
	return s.Type
}

func (s *ListSchemasResponseBodyDataSchemas) SetComment(v string) *ListSchemasResponseBodyDataSchemas {
	s.Comment = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) SetCreationTime(v int64) *ListSchemasResponseBodyDataSchemas {
	s.CreationTime = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) SetModifiedTime(v int64) *ListSchemasResponseBodyDataSchemas {
	s.ModifiedTime = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) SetName(v string) *ListSchemasResponseBodyDataSchemas {
	s.Name = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) SetOwner(v string) *ListSchemasResponseBodyDataSchemas {
	s.Owner = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) SetProjectName(v string) *ListSchemasResponseBodyDataSchemas {
	s.ProjectName = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) SetType(v string) *ListSchemasResponseBodyDataSchemas {
	s.Type = &v
	return s
}

func (s *ListSchemasResponseBodyDataSchemas) Validate() error {
	return dara.Validate(s)
}
