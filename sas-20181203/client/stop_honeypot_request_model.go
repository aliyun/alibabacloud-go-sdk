// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopHoneypotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHoneypotId(v string) *StopHoneypotRequest
	GetHoneypotId() *string
	SetLang(v string) *StopHoneypotRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *StopHoneypotRequest
	GetResourceDirectoryAccountId() *int64
}

type StopHoneypotRequest struct {
	// The ID of the honeypot.
	//
	// > You can call the [ListHoneypot](~~ListHoneypot~~) operation to obtain this value.
	//
	// This parameter is required.
	//
	// example:
	//
	// 444c699ac151b183b04b562b1dc02639d504c9d097246a322de75c963fe*****
	HoneypotId *string `json:"HoneypotId,omitempty" xml:"HoneypotId,omitempty"`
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
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s StopHoneypotRequest) String() string {
	return dara.Prettify(s)
}

func (s StopHoneypotRequest) GoString() string {
	return s.String()
}

func (s *StopHoneypotRequest) GetHoneypotId() *string {
	return s.HoneypotId
}

func (s *StopHoneypotRequest) GetLang() *string {
	return s.Lang
}

func (s *StopHoneypotRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *StopHoneypotRequest) SetHoneypotId(v string) *StopHoneypotRequest {
	s.HoneypotId = &v
	return s
}

func (s *StopHoneypotRequest) SetLang(v string) *StopHoneypotRequest {
	s.Lang = &v
	return s
}

func (s *StopHoneypotRequest) SetResourceDirectoryAccountId(v int64) *StopHoneypotRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *StopHoneypotRequest) Validate() error {
	return dara.Validate(s)
}
