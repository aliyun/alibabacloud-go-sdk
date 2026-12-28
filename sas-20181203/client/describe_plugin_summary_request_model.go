// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePluginSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribePluginSummaryRequest
	GetLang() *string
	SetPluginName(v string) *DescribePluginSummaryRequest
	GetPluginName() *string
	SetResourceDirectoryAccountId(v int64) *DescribePluginSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribePluginSummaryRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the plug-in. Valid values:
	//
	// - alinet: AliNet.
	//
	// - alisecguard: Self-protection.
	//
	// - alihips: AliHips.
	//
	// - alidetect: AliDetect.
	//
	// - yundunmonitor: YundunMonitor.
	//
	// > This parameter is required. If it is not provided, the API returns HTTP 400 and the error code -101.
	//
	// example:
	//
	// alihips
	PluginName *string `json:"PluginName,omitempty" xml:"PluginName,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribePluginSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePluginSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribePluginSummaryRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribePluginSummaryRequest) GetPluginName() *string {
	return s.PluginName
}

func (s *DescribePluginSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePluginSummaryRequest) SetLang(v string) *DescribePluginSummaryRequest {
	s.Lang = &v
	return s
}

func (s *DescribePluginSummaryRequest) SetPluginName(v string) *DescribePluginSummaryRequest {
	s.PluginName = &v
	return s
}

func (s *DescribePluginSummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribePluginSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePluginSummaryRequest) Validate() error {
	return dara.Validate(s)
}
