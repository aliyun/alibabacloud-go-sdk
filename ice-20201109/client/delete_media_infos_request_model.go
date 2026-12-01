// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMediaInfosRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeletePhysicalFiles(v bool) *DeleteMediaInfosRequest
	GetDeletePhysicalFiles() *bool
	SetInputURLs(v string) *DeleteMediaInfosRequest
	GetInputURLs() *string
	SetMediaIds(v string) *DeleteMediaInfosRequest
	GetMediaIds() *string
}

type DeleteMediaInfosRequest struct {
	// Specifies whether to delete the physical files of the media assets. If the storage address of a media asset is a user-owned OSS bucket, you must authorize the AliyunICEDefaultRole service role in advance<props="china">. For more information, see [Delete recorded files (OSS authorization management)](https://www.alibabacloud.com/help/en/ims/user-guide/record#0737d9c437bmn).
	//
	// example:
	//
	// false
	DeletePhysicalFiles *bool `json:"DeletePhysicalFiles,omitempty" xml:"DeletePhysicalFiles,omitempty"`
	// The URLs of the media assets to be deleted in the corresponding system. The files corresponding to the URLs must be registered in IMS first. Separate multiple URLs with commas (,). Two formats are supported: 1. http(s)://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4? 2. OSS://example-bucket/example.mp4? In the second format, the default OSS region is the same as the service registration area.
	//
	// example:
	//
	// http(s)://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4?
	InputURLs *string `json:"InputURLs,omitempty" xml:"InputURLs,omitempty"`
	// The IMS media asset IDs. Separate multiple IDs with commas (,). If the MediaIds parameter is empty, the InputURLs parameter must not be empty.
	//
	// example:
	//
	// ****20b48fb04483915d4f2cd8ac****,****15d4a4b0448391508f2cb486****
	MediaIds *string `json:"MediaIds,omitempty" xml:"MediaIds,omitempty"`
}

func (s DeleteMediaInfosRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMediaInfosRequest) GoString() string {
	return s.String()
}

func (s *DeleteMediaInfosRequest) GetDeletePhysicalFiles() *bool {
	return s.DeletePhysicalFiles
}

func (s *DeleteMediaInfosRequest) GetInputURLs() *string {
	return s.InputURLs
}

func (s *DeleteMediaInfosRequest) GetMediaIds() *string {
	return s.MediaIds
}

func (s *DeleteMediaInfosRequest) SetDeletePhysicalFiles(v bool) *DeleteMediaInfosRequest {
	s.DeletePhysicalFiles = &v
	return s
}

func (s *DeleteMediaInfosRequest) SetInputURLs(v string) *DeleteMediaInfosRequest {
	s.InputURLs = &v
	return s
}

func (s *DeleteMediaInfosRequest) SetMediaIds(v string) *DeleteMediaInfosRequest {
	s.MediaIds = &v
	return s
}

func (s *DeleteMediaInfosRequest) Validate() error {
	return dara.Validate(s)
}
