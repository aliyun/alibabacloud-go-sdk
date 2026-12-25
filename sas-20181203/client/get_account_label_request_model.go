// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAccountLabelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLabelList(v []*string) *GetAccountLabelRequest
	GetLabelList() []*string
	SetLang(v string) *GetAccountLabelRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetAccountLabelRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAccountLabelRequest struct {
	// The labels.
	//
	// This parameter is required.
	LabelList []*string `json:"LabelList,omitempty" xml:"LabelList,omitempty" type:"Repeated"`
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
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAccountLabelRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAccountLabelRequest) GoString() string {
	return s.String()
}

func (s *GetAccountLabelRequest) GetLabelList() []*string {
	return s.LabelList
}

func (s *GetAccountLabelRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAccountLabelRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAccountLabelRequest) SetLabelList(v []*string) *GetAccountLabelRequest {
	s.LabelList = v
	return s
}

func (s *GetAccountLabelRequest) SetLang(v string) *GetAccountLabelRequest {
	s.Lang = &v
	return s
}

func (s *GetAccountLabelRequest) SetResourceDirectoryAccountId(v int64) *GetAccountLabelRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAccountLabelRequest) Validate() error {
	return dara.Validate(s)
}
