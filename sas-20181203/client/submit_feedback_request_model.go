// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitFeedbackRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUserAttachments(v []*string) *SubmitFeedbackRequest
	GetUserAttachments() []*string
	SetUserContent(v string) *SubmitFeedbackRequest
	GetUserContent() *string
}

type SubmitFeedbackRequest struct {
	// The list of keys for the uploaded attachments.
	UserAttachments []*string `json:"UserAttachments,omitempty" xml:"UserAttachments,omitempty" type:"Repeated"`
	// The feedback content.
	//
	// This parameter is required.
	//
	// example:
	//
	// The \"field\" field needs to be made accessible.
	UserContent *string `json:"UserContent,omitempty" xml:"UserContent,omitempty"`
}

func (s SubmitFeedbackRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitFeedbackRequest) GoString() string {
	return s.String()
}

func (s *SubmitFeedbackRequest) GetUserAttachments() []*string {
	return s.UserAttachments
}

func (s *SubmitFeedbackRequest) GetUserContent() *string {
	return s.UserContent
}

func (s *SubmitFeedbackRequest) SetUserAttachments(v []*string) *SubmitFeedbackRequest {
	s.UserAttachments = v
	return s
}

func (s *SubmitFeedbackRequest) SetUserContent(v string) *SubmitFeedbackRequest {
	s.UserContent = &v
	return s
}

func (s *SubmitFeedbackRequest) Validate() error {
	return dara.Validate(s)
}
