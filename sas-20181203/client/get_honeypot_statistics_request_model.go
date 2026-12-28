// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHoneypotStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetHoneypotStatisticsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetHoneypotStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type GetHoneypotStatisticsRequest struct {
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetHoneypotStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHoneypotStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetHoneypotStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *GetHoneypotStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetHoneypotStatisticsRequest) SetLang(v string) *GetHoneypotStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *GetHoneypotStatisticsRequest) SetResourceDirectoryAccountId(v int64) *GetHoneypotStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetHoneypotStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
