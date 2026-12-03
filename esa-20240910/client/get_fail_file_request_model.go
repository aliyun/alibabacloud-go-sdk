// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFailFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSiteId(v int64) *GetFailFileRequest
	GetSiteId() *int64
	SetUploadId(v int64) *GetFailFileRequest
	GetUploadId() *int64
}

type GetFailFileRequest struct {
	// The site ID. You can obtain the site ID by calling the [ListSites](~~ListSites~~) operation.
	//
	// 	Notice: This parameter is required when you query failed files.
	//
	// example:
	//
	// 123456789****
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The file upload task ID. You can obtain the task ID by calling the [UploadFile](https://help.aliyun.com/document_detail/2850466.html) operation to create an upload task, or by calling the [ListUploadTasks](https://help.aliyun.com/document_detail/2851127.html) operation to query existing tasks.
	//
	// 	Notice: This parameter is required. If it is not provided, the operation returns InvalidParameters(400). If a non-existent task ID is specified, the operation returns InvalidTaskId.Malformed(400).
	//
	// example:
	//
	// 1593805857882113
	UploadId *int64 `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
}

func (s GetFailFileRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFailFileRequest) GoString() string {
	return s.String()
}

func (s *GetFailFileRequest) GetSiteId() *int64 {
	return s.SiteId
}

func (s *GetFailFileRequest) GetUploadId() *int64 {
	return s.UploadId
}

func (s *GetFailFileRequest) SetSiteId(v int64) *GetFailFileRequest {
	s.SiteId = &v
	return s
}

func (s *GetFailFileRequest) SetUploadId(v int64) *GetFailFileRequest {
	s.UploadId = &v
	return s
}

func (s *GetFailFileRequest) Validate() error {
	return dara.Validate(s)
}
