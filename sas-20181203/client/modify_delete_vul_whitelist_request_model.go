// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDeleteVulWhitelistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWhitelist(v string) *ModifyDeleteVulWhitelistRequest
	GetWhitelist() *string
}

type ModifyDeleteVulWhitelistRequest struct {
	// The vulnerability whitelist entries to remove. The value of this parameter is in JSON format.
	//
	// example:
	//
	// "[{"Type":"sys","TargetInfo":"{\"type\":\"GroupId\",\"uuids\":[],\"groupIds\":[9273980]}","AliasName":"2021-09 Servicing Stack Update for Windows Server 2016 for x64-based Systems (KB5005698)","Id":2351979,"Reason":"c","Name":"5005698","id":2}]"
	Whitelist *string `json:"Whitelist,omitempty" xml:"Whitelist,omitempty"`
}

func (s ModifyDeleteVulWhitelistRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDeleteVulWhitelistRequest) GoString() string {
	return s.String()
}

func (s *ModifyDeleteVulWhitelistRequest) GetWhitelist() *string {
	return s.Whitelist
}

func (s *ModifyDeleteVulWhitelistRequest) SetWhitelist(v string) *ModifyDeleteVulWhitelistRequest {
	s.Whitelist = &v
	return s
}

func (s *ModifyDeleteVulWhitelistRequest) Validate() error {
	return dara.Validate(s)
}
