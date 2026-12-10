// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLogviewTableDownloadUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExtendParams(v string) *GetLogviewTableDownloadUrlRequest
	GetExtendParams() *string
	SetUseVpcEndpoint(v bool) *GetLogviewTableDownloadUrlRequest
	GetUseVpcEndpoint() *bool
}

type GetLogviewTableDownloadUrlRequest struct {
	// The JSON string of extended parameters. Both keys and values are strings. You can use the version key to specify the version of the LogView table data.
	//
	// example:
	//
	// {"version":"detail"}
	ExtendParams *string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
	// Specifies whether to generate a VPC download URL. A value of true indicates that a VPC endpoint is used. Default value: false.
	//
	// example:
	//
	// false
	UseVpcEndpoint *bool `json:"useVpcEndpoint,omitempty" xml:"useVpcEndpoint,omitempty"`
}

func (s GetLogviewTableDownloadUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLogviewTableDownloadUrlRequest) GoString() string {
	return s.String()
}

func (s *GetLogviewTableDownloadUrlRequest) GetExtendParams() *string {
	return s.ExtendParams
}

func (s *GetLogviewTableDownloadUrlRequest) GetUseVpcEndpoint() *bool {
	return s.UseVpcEndpoint
}

func (s *GetLogviewTableDownloadUrlRequest) SetExtendParams(v string) *GetLogviewTableDownloadUrlRequest {
	s.ExtendParams = &v
	return s
}

func (s *GetLogviewTableDownloadUrlRequest) SetUseVpcEndpoint(v bool) *GetLogviewTableDownloadUrlRequest {
	s.UseVpcEndpoint = &v
	return s
}

func (s *GetLogviewTableDownloadUrlRequest) Validate() error {
	return dara.Validate(s)
}
