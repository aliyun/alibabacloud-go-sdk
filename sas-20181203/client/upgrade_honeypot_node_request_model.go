// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeHoneypotNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowHoneypotAccessInternet(v bool) *UpgradeHoneypotNodeRequest
	GetAllowHoneypotAccessInternet() *bool
	SetLang(v string) *UpgradeHoneypotNodeRequest
	GetLang() *string
	SetNodeId(v string) *UpgradeHoneypotNodeRequest
	GetNodeId() *string
	SetResourceDirectoryAccountId(v int64) *UpgradeHoneypotNodeRequest
	GetResourceDirectoryAccountId() *int64
}

type UpgradeHoneypotNodeRequest struct {
	// Specifies whether to allow the honeypot to access the Internet. Valid values:
	//
	// - **true**: Allowed.
	//
	// - **false**: Not allowed.
	//
	// example:
	//
	// true
	AllowHoneypotAccessInternet *bool `json:"AllowHoneypotAccessInternet,omitempty" xml:"AllowHoneypotAccessInternet,omitempty"`
	// The language of the request and response.
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the management node to be upgraded.
	//
	// >You can call the [ListHoneypotNode](~~ListHoneypotNode~~) operation to obtain this parameter.
	//
	// Note: This parameter is actually required. If it is not provided, the API returns InvalidParam(400).
	//
	// example:
	//
	// a882e590-b87b-45a6-87b9-d0a3e5a0****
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

func (s UpgradeHoneypotNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeHoneypotNodeRequest) GoString() string {
	return s.String()
}

func (s *UpgradeHoneypotNodeRequest) GetAllowHoneypotAccessInternet() *bool {
	return s.AllowHoneypotAccessInternet
}

func (s *UpgradeHoneypotNodeRequest) GetLang() *string {
	return s.Lang
}

func (s *UpgradeHoneypotNodeRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *UpgradeHoneypotNodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpgradeHoneypotNodeRequest) SetAllowHoneypotAccessInternet(v bool) *UpgradeHoneypotNodeRequest {
	s.AllowHoneypotAccessInternet = &v
	return s
}

func (s *UpgradeHoneypotNodeRequest) SetLang(v string) *UpgradeHoneypotNodeRequest {
	s.Lang = &v
	return s
}

func (s *UpgradeHoneypotNodeRequest) SetNodeId(v string) *UpgradeHoneypotNodeRequest {
	s.NodeId = &v
	return s
}

func (s *UpgradeHoneypotNodeRequest) SetResourceDirectoryAccountId(v int64) *UpgradeHoneypotNodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpgradeHoneypotNodeRequest) Validate() error {
	return dara.Validate(s)
}
