// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConsoleFuncGrayStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCondition(v string) *GetConsoleFuncGrayStatusRequest
	GetCondition() *string
	SetLang(v string) *GetConsoleFuncGrayStatusRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetConsoleFuncGrayStatusRequest
	GetResourceDirectoryAccountId() *int64
}

type GetConsoleFuncGrayStatusRequest struct {
	// The name of the feature module.
	//
	// example:
	//
	// vpcConsoleSwitch
	Condition *string `json:"Condition,omitempty" xml:"Condition,omitempty"`
	// Specifies the language of the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetConsoleFuncGrayStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetConsoleFuncGrayStatusRequest) GoString() string {
	return s.String()
}

func (s *GetConsoleFuncGrayStatusRequest) GetCondition() *string {
	return s.Condition
}

func (s *GetConsoleFuncGrayStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *GetConsoleFuncGrayStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetConsoleFuncGrayStatusRequest) SetCondition(v string) *GetConsoleFuncGrayStatusRequest {
	s.Condition = &v
	return s
}

func (s *GetConsoleFuncGrayStatusRequest) SetLang(v string) *GetConsoleFuncGrayStatusRequest {
	s.Lang = &v
	return s
}

func (s *GetConsoleFuncGrayStatusRequest) SetResourceDirectoryAccountId(v int64) *GetConsoleFuncGrayStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetConsoleFuncGrayStatusRequest) Validate() error {
	return dara.Validate(s)
}
