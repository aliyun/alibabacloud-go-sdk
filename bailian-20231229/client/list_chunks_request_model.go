// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChunksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFields(v []*string) *ListChunksRequest
	GetFields() []*string
	SetFileId(v string) *ListChunksRequest
	GetFileId() *string
	SetFiled(v string) *ListChunksRequest
	GetFiled() *string
	SetIndexId(v string) *ListChunksRequest
	GetIndexId() *string
	SetPageNum(v int32) *ListChunksRequest
	GetPageNum() *int32
	SetPageSize(v int32) *ListChunksRequest
	GetPageSize() *int32
}

type ListChunksRequest struct {
	// Fields is an array of field names used to filter non-private fields (prefixed with an underscore) in the Metadata field returned by this operation. By default, if Fields is empty, all non-private fields in the Metadata field are returned. If you want the returned Metadata field to contain only specific non-private fields, such as title, pass title here.
	//
	// Default value: empty.
	Fields []*string `json:"Fields,omitempty" xml:"Fields,omitempty" type:"Repeated"`
	// <props="china">
	//
	// The file ID, which is the FileId returned by the **AddFile*	- operation. You do not need to pass this field for data query or image Q&A knowledge bases. You must pass this field for document search or audio/video search knowledge bases. You can also obtain the file ID by going to the **Files*	- tab on the [Application Data](https://bailian.console.aliyun.com/?tab=app#/data-center) page and clicking the ID icon next to the file name. You can use the file ID to filter the returned chunks. Default value: empty.
	//
	//
	//
	//
	// <props="intl">
	//
	// The file ID, which is the FileId returned by the **AddFile*	- operation. You do not need to pass this field for data query or image Q&A knowledge bases. You must pass this field for document search knowledge bases. You can also obtain the file ID by going to the **Files*	- tab on the [Application Data](https://modelstudio.console.alibabacloud.com/?tab=app#/data-center) page and clicking the ID icon next to the file name. You can use the file ID to filter the returned chunks. Default value: empty.
	//
	// example:
	//
	// file_5f03dfea56da4050ab68d61871fc4cb3_xxxxxxxx
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// This field is the file ID field in the legacy Alibaba Cloud Model Studio SDK. Its usage and default value are exactly the same as those of the FileId field. If you use the Alibaba Cloud Model Studio SDK of the following versions or later, we recommend that you use the FileId field to specify the file ID. If you use the Swift Alibaba Cloud Model Studio SDK, continue to use this field.
	//
	// - Java (asynchronous): 1.0.18
	//
	// - Java: 1.10.2
	//
	// - TypeScript: 1.10.2
	//
	// - Go: 1.10.2
	//
	// - PHP: 1.10.2
	//
	// - Python: 1.10.2
	//
	// - C#: 1.10.2
	//
	// - C++: 1.10.17
	//
	// > **How to check the Alibaba Cloud Model Studio SDK version**: Go to the <props="china">[Alibaba Cloud Model Studio SDK Center](https://api.aliyun.com/api-tools/sdk/bailian?version=2023-12-29)<props="intl">[Alibaba Cloud Model Studio SDK Center](https://api.alibabacloud.com/api-tools/sdk/bailian?version=2023-12-29), click **Install*	- in the left-side navigation pane, select **2023-12-29*	- for the API version, select your programming language, and then click **Historical Versions**.
	//
	// example:
	//
	// file_5f03dfea56da4050ab68d61871fc4cb3_xxxxxxxx
	Filed *string `json:"Filed,omitempty" xml:"Filed,omitempty"`
	// The knowledge base ID, which is the Data.Id returned by the **CreateIndex*	- operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// otoru9xxxx
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// The page number to query. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// Specifies the number of text chunks to display per page in a paging query. Maximum value: 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListChunksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListChunksRequest) GoString() string {
	return s.String()
}

func (s *ListChunksRequest) GetFields() []*string {
	return s.Fields
}

func (s *ListChunksRequest) GetFileId() *string {
	return s.FileId
}

func (s *ListChunksRequest) GetFiled() *string {
	return s.Filed
}

func (s *ListChunksRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *ListChunksRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *ListChunksRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListChunksRequest) SetFields(v []*string) *ListChunksRequest {
	s.Fields = v
	return s
}

func (s *ListChunksRequest) SetFileId(v string) *ListChunksRequest {
	s.FileId = &v
	return s
}

func (s *ListChunksRequest) SetFiled(v string) *ListChunksRequest {
	s.Filed = &v
	return s
}

func (s *ListChunksRequest) SetIndexId(v string) *ListChunksRequest {
	s.IndexId = &v
	return s
}

func (s *ListChunksRequest) SetPageNum(v int32) *ListChunksRequest {
	s.PageNum = &v
	return s
}

func (s *ListChunksRequest) SetPageSize(v int32) *ListChunksRequest {
	s.PageSize = &v
	return s
}

func (s *ListChunksRequest) Validate() error {
	return dara.Validate(s)
}
