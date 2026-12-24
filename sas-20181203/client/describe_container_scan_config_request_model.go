// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerScanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeContainerScanConfigRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeContainerScanConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeContainerScanConfigRequest struct {
	// The language type for the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeContainerScanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerScanConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerScanConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeContainerScanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerScanConfigRequest) SetLang(v string) *DescribeContainerScanConfigRequest {
	s.Lang = &v
	return s
}

func (s *DescribeContainerScanConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerScanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerScanConfigRequest) Validate() error {
	return dara.Validate(s)
}
