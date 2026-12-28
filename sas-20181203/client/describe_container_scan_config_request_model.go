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
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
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
