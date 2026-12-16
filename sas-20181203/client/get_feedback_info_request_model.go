// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFeedbackInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeedbackId(v string) *GetFeedbackInfoRequest
	GetFeedbackId() *string
	SetLang(v string) *GetFeedbackInfoRequest
	GetLang() *string
}

type GetFeedbackInfoRequest struct {
	// The ID of the feedback ticket.
	//
	// > You can call the [ListFeedback](~~ListFeedback~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 818a1fa5-42d8-48d8-8a24-8d67ed9e****
	FeedbackId *string `json:"FeedbackId,omitempty" xml:"FeedbackId,omitempty"`
	// The language of the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s GetFeedbackInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFeedbackInfoRequest) GoString() string {
	return s.String()
}

func (s *GetFeedbackInfoRequest) GetFeedbackId() *string {
	return s.FeedbackId
}

func (s *GetFeedbackInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *GetFeedbackInfoRequest) SetFeedbackId(v string) *GetFeedbackInfoRequest {
	s.FeedbackId = &v
	return s
}

func (s *GetFeedbackInfoRequest) SetLang(v string) *GetFeedbackInfoRequest {
	s.Lang = &v
	return s
}

func (s *GetFeedbackInfoRequest) Validate() error {
	return dara.Validate(s)
}
