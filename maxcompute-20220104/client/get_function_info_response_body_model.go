// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFunctionInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetFunctionInfoResponseBodyData) *GetFunctionInfoResponseBody
	GetData() *GetFunctionInfoResponseBodyData
	SetRequestId(v string) *GetFunctionInfoResponseBody
	GetRequestId() *string
}

type GetFunctionInfoResponseBody struct {
	// The metadata of the objective function.
	Data *GetFunctionInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID of the call. You can use this ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetFunctionInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFunctionInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetFunctionInfoResponseBody) GetData() *GetFunctionInfoResponseBodyData {
	return s.Data
}

func (s *GetFunctionInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFunctionInfoResponseBody) SetData(v *GetFunctionInfoResponseBodyData) *GetFunctionInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetFunctionInfoResponseBody) SetRequestId(v string) *GetFunctionInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFunctionInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFunctionInfoResponseBodyData struct {
	// The class path that implements the function.
	//
	// example:
	//
	// com.example.udf.ExampleFunction
	Class *string `json:"class,omitempty" xml:"class,omitempty"`
	// The creation time of the function. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreationTime *int64 `json:"creationTime,omitempty" xml:"creationTime,omitempty"`
	// The display name that consists of the project, schema, and function name.
	//
	// example:
	//
	// EXAMPLE_PROJECT.EXAMPLE_SCHEMA.example_function
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The function name.
	//
	// example:
	//
	// example_function
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The account identifier of the object owner.
	//
	// example:
	//
	// 1234567890123456
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The list of full names of resources referenced by the function, returned as strings.
	//
	// example:
	//
	// [example_project.example_schema.example.jar]
	Resources *string `json:"resources,omitempty" xml:"resources,omitempty"`
	// The name of the target schema.
	//
	// example:
	//
	// example_schema
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s GetFunctionInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetFunctionInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetFunctionInfoResponseBodyData) GetClass() *string {
	return s.Class
}

func (s *GetFunctionInfoResponseBodyData) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *GetFunctionInfoResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetFunctionInfoResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetFunctionInfoResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetFunctionInfoResponseBodyData) GetResources() *string {
	return s.Resources
}

func (s *GetFunctionInfoResponseBodyData) GetSchema() *string {
	return s.Schema
}

func (s *GetFunctionInfoResponseBodyData) SetClass(v string) *GetFunctionInfoResponseBodyData {
	s.Class = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) SetCreationTime(v int64) *GetFunctionInfoResponseBodyData {
	s.CreationTime = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) SetDisplayName(v string) *GetFunctionInfoResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) SetName(v string) *GetFunctionInfoResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) SetOwner(v string) *GetFunctionInfoResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) SetResources(v string) *GetFunctionInfoResponseBodyData {
	s.Resources = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) SetSchema(v string) *GetFunctionInfoResponseBodyData {
	s.Schema = &v
	return s
}

func (s *GetFunctionInfoResponseBodyData) Validate() error {
	return dara.Validate(s)
}
