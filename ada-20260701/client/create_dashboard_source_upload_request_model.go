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
	SetSizeBytes(v int32) *CreateDashboardSourceUploadRequest
	GetSizeBytes() *int32
}

type CreateDashboardSourceUploadRequest struct {
	// The Object Storage Service (OSS) upload endpoint type. Valid values: `PUBLIC` (Internet endpoint, default) and `VPC` (Alibaba Cloud internal VPC endpoint).
	//
	// example:
	//
	// PUBLIC
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The exact byte size of the envelope JSON file to be uploaded, in bytes. Valid values: 1 to 2097152 (2 MiB). The actual size of the uploaded file must strictly match this value.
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

func (s *CreateDashboardSourceUploadRequest) GetSizeBytes() *int32 {
	return s.SizeBytes
}

func (s *CreateDashboardSourceUploadRequest) SetEndpoint(v string) *CreateDashboardSourceUploadRequest {
	s.Endpoint = &v
	return s
}

func (s *CreateDashboardSourceUploadRequest) SetSizeBytes(v int32) *CreateDashboardSourceUploadRequest {
	s.SizeBytes = &v
	return s
}

func (s *CreateDashboardSourceUploadRequest) Validate() error {
	return dara.Validate(s)
}
