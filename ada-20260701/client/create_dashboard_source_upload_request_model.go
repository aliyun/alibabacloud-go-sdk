// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDashboardSourceUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndpoint(v string) *CreateDashboardSourceUploadRequest
	GetEndpoint() *string
	SetPurpose(v string) *CreateDashboardSourceUploadRequest
	GetPurpose() *string
	SetSizeBytes(v int32) *CreateDashboardSourceUploadRequest
	GetSizeBytes() *int32
}

type CreateDashboardSourceUploadRequest struct {
	// The type of the Object Storage Service (OSS) upload endpoint. Valid values:
	//
	// - PUBLIC: the public endpoint. This is the default value.
	//
	// - VPC: the VPC endpoint on the Alibaba Cloud internal network.
	//
	// example:
	//
	// PUBLIC
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The purpose of the uploaded file. Valid values:
	//
	// - SOURCE: the authoring source JSON file. This is the default value. The maximum size is 2 MiB. The file name is source.json and the media type is application/json.
	//
	// - THUMBNAIL: the WebP thumbnail of the dashboard. The maximum size is 512 KiB. The file name is thumbnail.webp and the media type is image/webp.
	//
	// example:
	//
	// SOURCE
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// The exact size in bytes of the envelope JSON file to be uploaded. Valid values: 1 to 2097152 (2 MiB). The actual size of the uploaded file must strictly match this value.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2048
	SizeBytes *int32 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s CreateDashboardSourceUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardSourceUploadRequest) GoString() string {
	return s.String()
}

func (s *CreateDashboardSourceUploadRequest) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateDashboardSourceUploadRequest) GetPurpose() *string {
	return s.Purpose
}

func (s *CreateDashboardSourceUploadRequest) GetSizeBytes() *int32 {
	return s.SizeBytes
}

func (s *CreateDashboardSourceUploadRequest) SetEndpoint(v string) *CreateDashboardSourceUploadRequest {
	s.Endpoint = &v
	return s
}

func (s *CreateDashboardSourceUploadRequest) SetPurpose(v string) *CreateDashboardSourceUploadRequest {
	s.Purpose = &v
	return s
}

func (s *CreateDashboardSourceUploadRequest) SetSizeBytes(v int32) *CreateDashboardSourceUploadRequest {
	s.SizeBytes = &v
	return s
}

func (s *CreateDashboardSourceUploadRequest) Validate() error {
	return dara.Validate(s)
}
