// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteHoneypotNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DeleteHoneypotNodeRequest
	GetLang() *string
	SetNodeId(v string) *DeleteHoneypotNodeRequest
	GetNodeId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteHoneypotNodeRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteHoneypotNodeRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - zh: Chinese
	//
	// - en: English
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
	// 670baeee-86c4-46b9-8200-a2c38141a453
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

func (s DeleteHoneypotNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteHoneypotNodeRequest) GoString() string {
	return s.String()
}

func (s *DeleteHoneypotNodeRequest) GetLang() *string {
	return s.Lang
}

func (s *DeleteHoneypotNodeRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *DeleteHoneypotNodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteHoneypotNodeRequest) SetLang(v string) *DeleteHoneypotNodeRequest {
	s.Lang = &v
	return s
}

func (s *DeleteHoneypotNodeRequest) SetNodeId(v string) *DeleteHoneypotNodeRequest {
	s.NodeId = &v
	return s
}

func (s *DeleteHoneypotNodeRequest) SetResourceDirectoryAccountId(v int64) *DeleteHoneypotNodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteHoneypotNodeRequest) Validate() error {
	return dara.Validate(s)
}
