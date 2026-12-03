// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddRcsSignMenuRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMenuContent(v string) *AddRcsSignMenuRequest
	GetMenuContent() *string
	SetSignName(v string) *AddRcsSignMenuRequest
	GetSignName() *string
}

type AddRcsSignMenuRequest struct {
	// The menu content in JSON format. For more information about the menu format, see the MenuContent fixed menu syntax description below.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"menu":{"entries":[{"reply":{"displayText":"reply1","postback":{"data":"set_by_chatbot_reply1"}}}]}}
	MenuContent *string `json:"MenuContent,omitempty" xml:"MenuContent,omitempty"`
	// The name of the text message signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s AddRcsSignMenuRequest) String() string {
	return dara.Prettify(s)
}

func (s AddRcsSignMenuRequest) GoString() string {
	return s.String()
}

func (s *AddRcsSignMenuRequest) GetMenuContent() *string {
	return s.MenuContent
}

func (s *AddRcsSignMenuRequest) GetSignName() *string {
	return s.SignName
}

func (s *AddRcsSignMenuRequest) SetMenuContent(v string) *AddRcsSignMenuRequest {
	s.MenuContent = &v
	return s
}

func (s *AddRcsSignMenuRequest) SetSignName(v string) *AddRcsSignMenuRequest {
	s.SignName = &v
	return s
}

func (s *AddRcsSignMenuRequest) Validate() error {
	return dara.Validate(s)
}
