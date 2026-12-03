// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iUploadFileAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSiteId(v int64) *UploadFileAdvanceRequest
	GetSiteId() *int64
	SetType(v string) *UploadFileAdvanceRequest
	GetType() *string
	SetUploadTaskName(v string) *UploadFileAdvanceRequest
	GetUploadTaskName() *string
	SetUrlObject(v io.Reader) *UploadFileAdvanceRequest
	GetUrlObject() io.Reader
}

type UploadFileAdvanceRequest struct {
	// The site ID. You can obtain the site ID by calling the [ListSites](https://help.aliyun.com/document_detail/2850189.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456789****
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The type of the refresh or prefetch task. Valid values:
	//
	// - **file**: file refresh. This is the default value.
	//
	// - **preload**: file prefetch.
	//
	// - **directory**: directory refresh.
	//
	// - **ignoreParams**: parameter-ignored refresh.
	//
	// This parameter is required.
	//
	// example:
	//
	// file
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The name of the upload task.
	//
	// This parameter is required.
	//
	// example:
	//
	// purge_task_2024_11_11
	UploadTaskName *string `json:"UploadTaskName,omitempty" xml:"UploadTaskName,omitempty"`
	// The URL of the file stored in OSS for refresh or prefetch. The Url parameter accepts URLs in the following formats:
	//
	// - Transit URL (recommended): automatically generated through the file transfer feature in the ESA console or SDK.
	//
	// - OSS pre-signed HTTPS URL: generated after you upload the file to an authorized OSS bucket. The isFileTransferUrl field indicates whether the transit URL mode is used.
	//
	// - Any publicly accessible HTTP(S) URL: in non-SDK scenarios, you can upload the file to any publicly accessible HTTP service and enter the URL. The URL is not limited to an OSS address.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://XXXXXX.oss-cn-hangzhou.aliyuncs.com/{prefix}_{account_uid}_{hash}
	UrlObject io.Reader `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s UploadFileAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadFileAdvanceRequest) GoString() string {
	return s.String()
}

func (s *UploadFileAdvanceRequest) GetSiteId() *int64 {
	return s.SiteId
}

func (s *UploadFileAdvanceRequest) GetType() *string {
	return s.Type
}

func (s *UploadFileAdvanceRequest) GetUploadTaskName() *string {
	return s.UploadTaskName
}

func (s *UploadFileAdvanceRequest) GetUrlObject() io.Reader {
	return s.UrlObject
}

func (s *UploadFileAdvanceRequest) SetSiteId(v int64) *UploadFileAdvanceRequest {
	s.SiteId = &v
	return s
}

func (s *UploadFileAdvanceRequest) SetType(v string) *UploadFileAdvanceRequest {
	s.Type = &v
	return s
}

func (s *UploadFileAdvanceRequest) SetUploadTaskName(v string) *UploadFileAdvanceRequest {
	s.UploadTaskName = &v
	return s
}

func (s *UploadFileAdvanceRequest) SetUrlObject(v io.Reader) *UploadFileAdvanceRequest {
	s.UrlObject = v
	return s
}

func (s *UploadFileAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
