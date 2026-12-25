// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetCategoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAssetCategoriesResponseBodyData) *ListAssetCategoriesResponseBody
	GetData() []*ListAssetCategoriesResponseBodyData
	SetErrorCode(v string) *ListAssetCategoriesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListAssetCategoriesResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *ListAssetCategoriesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAssetCategoriesResponseBody
	GetSuccess() *bool
}

type ListAssetCategoriesResponseBody struct {
	// The folder tree (up to 4 levels).
	Data []*ListAssetCategoriesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListAssetCategoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCategoriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAssetCategoriesResponseBody) GetData() []*ListAssetCategoriesResponseBodyData {
	return s.Data
}

func (s *ListAssetCategoriesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAssetCategoriesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListAssetCategoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAssetCategoriesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAssetCategoriesResponseBody) SetData(v []*ListAssetCategoriesResponseBodyData) *ListAssetCategoriesResponseBody {
	s.Data = v
	return s
}

func (s *ListAssetCategoriesResponseBody) SetErrorCode(v string) *ListAssetCategoriesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAssetCategoriesResponseBody) SetErrorMessage(v string) *ListAssetCategoriesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListAssetCategoriesResponseBody) SetRequestId(v string) *ListAssetCategoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAssetCategoriesResponseBody) SetSuccess(v bool) *ListAssetCategoriesResponseBody {
	s.Success = &v
	return s
}

func (s *ListAssetCategoriesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAssetCategoriesResponseBodyData struct {
	// The list of subfolders.
	Children []*ListAssetCategoriesResponseBodyDataChildren `json:"Children,omitempty" xml:"Children,omitempty" type:"Repeated"`
	// The level relative to the query starting point (starting from 1).
	//
	// example:
	//
	// 2
	Depth *int32 `json:"Depth,omitempty" xml:"Depth,omitempty"`
	// The folder description.
	//
	// example:
	//
	// Test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The folder ID.
	//
	// example:
	//
	// 526524
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The folder name.
	//
	// example:
	//
	// workspace-xxxx
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The folder path from the query starting point.
	//
	// example:
	//
	// /sandbox-prod/b/4/3081
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
}

func (s ListAssetCategoriesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCategoriesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAssetCategoriesResponseBodyData) GetChildren() []*ListAssetCategoriesResponseBodyDataChildren {
	return s.Children
}

func (s *ListAssetCategoriesResponseBodyData) GetDepth() *int32 {
	return s.Depth
}

func (s *ListAssetCategoriesResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *ListAssetCategoriesResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *ListAssetCategoriesResponseBodyData) GetName() *string {
	return s.Name
}

func (s *ListAssetCategoriesResponseBodyData) GetPath() *string {
	return s.Path
}

func (s *ListAssetCategoriesResponseBodyData) SetChildren(v []*ListAssetCategoriesResponseBodyDataChildren) *ListAssetCategoriesResponseBodyData {
	s.Children = v
	return s
}

func (s *ListAssetCategoriesResponseBodyData) SetDepth(v int32) *ListAssetCategoriesResponseBodyData {
	s.Depth = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyData) SetDescription(v string) *ListAssetCategoriesResponseBodyData {
	s.Description = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyData) SetId(v int64) *ListAssetCategoriesResponseBodyData {
	s.Id = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyData) SetName(v string) *ListAssetCategoriesResponseBodyData {
	s.Name = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyData) SetPath(v string) *ListAssetCategoriesResponseBodyData {
	s.Path = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyData) Validate() error {
	if s.Children != nil {
		for _, item := range s.Children {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAssetCategoriesResponseBodyDataChildren struct {
	// The list of subfolders.
	Children []*ListAssetCategoriesResponseBodyDataChildrenChildren `json:"Children,omitempty" xml:"Children,omitempty" type:"Repeated"`
	// The level relative to the query starting point (starting from 1).
	//
	// example:
	//
	// 2
	Depth *int32 `json:"Depth,omitempty" xml:"Depth,omitempty"`
	// The folder description.
	//
	// example:
	//
	// tf-testacccn-hangzhou-name531
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The folder ID.
	//
	// example:
	//
	// 526525
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The folder name.
	//
	// example:
	//
	// datasphere_dh_ods
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The folder path from the query starting point.
	//
	// example:
	//
	// bastionhost-cn-m7r1reel603
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
}

func (s ListAssetCategoriesResponseBodyDataChildren) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCategoriesResponseBodyDataChildren) GoString() string {
	return s.String()
}

func (s *ListAssetCategoriesResponseBodyDataChildren) GetChildren() []*ListAssetCategoriesResponseBodyDataChildrenChildren {
	return s.Children
}

func (s *ListAssetCategoriesResponseBodyDataChildren) GetDepth() *int32 {
	return s.Depth
}

func (s *ListAssetCategoriesResponseBodyDataChildren) GetDescription() *string {
	return s.Description
}

func (s *ListAssetCategoriesResponseBodyDataChildren) GetId() *int64 {
	return s.Id
}

func (s *ListAssetCategoriesResponseBodyDataChildren) GetName() *string {
	return s.Name
}

func (s *ListAssetCategoriesResponseBodyDataChildren) GetPath() *string {
	return s.Path
}

func (s *ListAssetCategoriesResponseBodyDataChildren) SetChildren(v []*ListAssetCategoriesResponseBodyDataChildrenChildren) *ListAssetCategoriesResponseBodyDataChildren {
	s.Children = v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildren) SetDepth(v int32) *ListAssetCategoriesResponseBodyDataChildren {
	s.Depth = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildren) SetDescription(v string) *ListAssetCategoriesResponseBodyDataChildren {
	s.Description = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildren) SetId(v int64) *ListAssetCategoriesResponseBodyDataChildren {
	s.Id = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildren) SetName(v string) *ListAssetCategoriesResponseBodyDataChildren {
	s.Name = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildren) SetPath(v string) *ListAssetCategoriesResponseBodyDataChildren {
	s.Path = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildren) Validate() error {
	if s.Children != nil {
		for _, item := range s.Children {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAssetCategoriesResponseBodyDataChildrenChildren struct {
	// The list of subfolders.
	Children []*ListAssetCategoriesResponseBodyDataChildrenChildrenChildren `json:"Children,omitempty" xml:"Children,omitempty" type:"Repeated"`
	// The level relative to the query starting point (starting from 1).
	//
	// example:
	//
	// 2
	Depth *int32 `json:"Depth,omitempty" xml:"Depth,omitempty"`
	// The folder description.
	//
	// example:
	//
	// Downloading (round 1/2880)
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The folder ID.
	//
	// example:
	//
	// 526523
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The folder name.
	//
	// example:
	//
	// Intelligent Decision Vehicle Control
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The folder path from the query starting point.
	//
	// example:
	//
	// ${path}
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
}

func (s ListAssetCategoriesResponseBodyDataChildrenChildren) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCategoriesResponseBodyDataChildrenChildren) GoString() string {
	return s.String()
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) GetChildren() []*ListAssetCategoriesResponseBodyDataChildrenChildrenChildren {
	return s.Children
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) GetDepth() *int32 {
	return s.Depth
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) GetDescription() *string {
	return s.Description
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) GetId() *int64 {
	return s.Id
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) GetName() *string {
	return s.Name
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) GetPath() *string {
	return s.Path
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) SetChildren(v []*ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) *ListAssetCategoriesResponseBodyDataChildrenChildren {
	s.Children = v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) SetDepth(v int32) *ListAssetCategoriesResponseBodyDataChildrenChildren {
	s.Depth = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) SetDescription(v string) *ListAssetCategoriesResponseBodyDataChildrenChildren {
	s.Description = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) SetId(v int64) *ListAssetCategoriesResponseBodyDataChildrenChildren {
	s.Id = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) SetName(v string) *ListAssetCategoriesResponseBodyDataChildrenChildren {
	s.Name = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) SetPath(v string) *ListAssetCategoriesResponseBodyDataChildrenChildren {
	s.Path = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildren) Validate() error {
	if s.Children != nil {
		for _, item := range s.Children {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAssetCategoriesResponseBodyDataChildrenChildrenChildren struct {
	// The level relative to the query starting point (starting from 1).
	//
	// example:
	//
	// 2
	Depth *int32 `json:"Depth,omitempty" xml:"Depth,omitempty"`
	// The folder description.
	//
	// example:
	//
	// tf-testacccn-hangzhou-name691-update
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The folder ID.
	//
	// example:
	//
	// 526524
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The folder name.
	//
	// example:
	//
	// ai-popapi-test-idor-template
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The folder path from the query starting point.
	//
	// example:
	//
	// /
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
}

func (s ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) GoString() string {
	return s.String()
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) GetDepth() *int32 {
	return s.Depth
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) GetDescription() *string {
	return s.Description
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) GetId() *int64 {
	return s.Id
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) GetName() *string {
	return s.Name
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) GetPath() *string {
	return s.Path
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) SetDepth(v int32) *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren {
	s.Depth = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) SetDescription(v string) *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren {
	s.Description = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) SetId(v int64) *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren {
	s.Id = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) SetName(v string) *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren {
	s.Name = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) SetPath(v string) *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren {
	s.Path = &v
	return s
}

func (s *ListAssetCategoriesResponseBodyDataChildrenChildrenChildren) Validate() error {
	return dara.Validate(s)
}
