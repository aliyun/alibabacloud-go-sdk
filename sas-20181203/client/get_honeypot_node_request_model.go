// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHoneypotNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetHoneypotNodeRequest
	GetLang() *string
	SetNodeId(v string) *GetHoneypotNodeRequest
	GetNodeId() *string
	SetResourceDirectoryAccountId(v int64) *GetHoneypotNodeRequest
	GetResourceDirectoryAccountId() *int64
}

type GetHoneypotNodeRequest struct {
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
	// The ID of the management node.
	//
	// >You can call the [ListHoneypotNode](~~ListHoneypotNode~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// d3dd3864-4e02-4abd-8b6a-8f5f6fec4715
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetHoneypotNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHoneypotNodeRequest) GoString() string {
	return s.String()
}

func (s *GetHoneypotNodeRequest) GetLang() *string {
	return s.Lang
}

func (s *GetHoneypotNodeRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *GetHoneypotNodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetHoneypotNodeRequest) SetLang(v string) *GetHoneypotNodeRequest {
	s.Lang = &v
	return s
}

func (s *GetHoneypotNodeRequest) SetNodeId(v string) *GetHoneypotNodeRequest {
	s.NodeId = &v
	return s
}

func (s *GetHoneypotNodeRequest) SetResourceDirectoryAccountId(v int64) *GetHoneypotNodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetHoneypotNodeRequest) Validate() error {
	return dara.Validate(s)
}
