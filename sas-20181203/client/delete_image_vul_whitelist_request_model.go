// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteImageVulWhitelistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIds(v string) *DeleteImageVulWhitelistRequest
	GetIds() *string
	SetLang(v string) *DeleteImageVulWhitelistRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DeleteImageVulWhitelistRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteImageVulWhitelistRequest struct {
	// The IDs of the vulnerability whitelists. Separate multiple IDs with commas (,). This parameter is required. If this parameter is not specified, the API returns an error response with Code: -101 (illegal parameter, param is ids).
	//
	// example:
	//
	// 123
	Ids *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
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
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteImageVulWhitelistRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteImageVulWhitelistRequest) GoString() string {
	return s.String()
}

func (s *DeleteImageVulWhitelistRequest) GetIds() *string {
	return s.Ids
}

func (s *DeleteImageVulWhitelistRequest) GetLang() *string {
	return s.Lang
}

func (s *DeleteImageVulWhitelistRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteImageVulWhitelistRequest) SetIds(v string) *DeleteImageVulWhitelistRequest {
	s.Ids = &v
	return s
}

func (s *DeleteImageVulWhitelistRequest) SetLang(v string) *DeleteImageVulWhitelistRequest {
	s.Lang = &v
	return s
}

func (s *DeleteImageVulWhitelistRequest) SetResourceDirectoryAccountId(v int64) *DeleteImageVulWhitelistRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteImageVulWhitelistRequest) Validate() error {
	return dara.Validate(s)
}
