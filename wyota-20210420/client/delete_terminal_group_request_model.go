// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTerminalGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMainBizType(v string) *DeleteTerminalGroupRequest
	GetMainBizType() *string
	SetTerminalGroupId(v string) *DeleteTerminalGroupRequest
	GetTerminalGroupId() *string
}

type DeleteTerminalGroupRequest struct {
	// The business type of the terminal.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
	// The ID of the terminal group to delete.
	//
	// example:
	//
	// tg-example
	TerminalGroupId *string `json:"TerminalGroupId,omitempty" xml:"TerminalGroupId,omitempty"`
}

func (s DeleteTerminalGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTerminalGroupRequest) GoString() string {
	return s.String()
}

func (s *DeleteTerminalGroupRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *DeleteTerminalGroupRequest) GetTerminalGroupId() *string {
	return s.TerminalGroupId
}

func (s *DeleteTerminalGroupRequest) SetMainBizType(v string) *DeleteTerminalGroupRequest {
	s.MainBizType = &v
	return s
}

func (s *DeleteTerminalGroupRequest) SetTerminalGroupId(v string) *DeleteTerminalGroupRequest {
	s.TerminalGroupId = &v
	return s
}

func (s *DeleteTerminalGroupRequest) Validate() error {
	return dara.Validate(s)
}
