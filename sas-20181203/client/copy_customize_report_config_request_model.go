// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCopyCustomizeReportConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *CopyCustomizeReportConfigRequest
	GetLang() *string
	SetReportId(v int64) *CopyCustomizeReportConfigRequest
	GetReportId() *int64
	SetResourceDirectoryAccountId(v int64) *CopyCustomizeReportConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *CopyCustomizeReportConfigRequest
	GetSourceIp() *string
}

type CopyCustomizeReportConfigRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The report ID.
	//
	// > You can call the [DescribeCustomizeReportList](~~DescribeCustomizeReportList~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 492742
	ReportId *int64 `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 59.46.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s CopyCustomizeReportConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s CopyCustomizeReportConfigRequest) GoString() string {
	return s.String()
}

func (s *CopyCustomizeReportConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *CopyCustomizeReportConfigRequest) GetReportId() *int64 {
	return s.ReportId
}

func (s *CopyCustomizeReportConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CopyCustomizeReportConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *CopyCustomizeReportConfigRequest) SetLang(v string) *CopyCustomizeReportConfigRequest {
	s.Lang = &v
	return s
}

func (s *CopyCustomizeReportConfigRequest) SetReportId(v int64) *CopyCustomizeReportConfigRequest {
	s.ReportId = &v
	return s
}

func (s *CopyCustomizeReportConfigRequest) SetResourceDirectoryAccountId(v int64) *CopyCustomizeReportConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CopyCustomizeReportConfigRequest) SetSourceIp(v string) *CopyCustomizeReportConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *CopyCustomizeReportConfigRequest) Validate() error {
	return dara.Validate(s)
}
