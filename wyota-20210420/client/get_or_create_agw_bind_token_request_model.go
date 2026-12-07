// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOrCreateAgwBindTokenRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMainBizType(v string) *GetOrCreateAgwBindTokenRequest
	GetMainBizType() *string
	SetTerminalGroupId(v string) *GetOrCreateAgwBindTokenRequest
	GetTerminalGroupId() *string
}

type GetOrCreateAgwBindTokenRequest struct {
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
	// The ID of the terminal group.
	//
	// example:
	//
	// tg-example
	TerminalGroupId *string `json:"TerminalGroupId,omitempty" xml:"TerminalGroupId,omitempty"`
}

func (s GetOrCreateAgwBindTokenRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOrCreateAgwBindTokenRequest) GoString() string {
	return s.String()
}

func (s *GetOrCreateAgwBindTokenRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *GetOrCreateAgwBindTokenRequest) GetTerminalGroupId() *string {
	return s.TerminalGroupId
}

func (s *GetOrCreateAgwBindTokenRequest) SetMainBizType(v string) *GetOrCreateAgwBindTokenRequest {
	s.MainBizType = &v
	return s
}

func (s *GetOrCreateAgwBindTokenRequest) SetTerminalGroupId(v string) *GetOrCreateAgwBindTokenRequest {
	s.TerminalGroupId = &v
	return s
}

func (s *GetOrCreateAgwBindTokenRequest) Validate() error {
	return dara.Validate(s)
}
