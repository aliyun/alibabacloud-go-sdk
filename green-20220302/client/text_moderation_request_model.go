// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTextModerationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetService(v string) *TextModerationRequest
	GetService() *string
	SetServiceParameters(v string) *TextModerationRequest
	GetServiceParameters() *string
}

type TextModerationRequest struct {
	// The type of the moderation service. Valid values:
	//
	// - nickname_detection: user nickname
	//
	// - chat_detection: chat interaction
	//
	// - comment_detection: feed comment
	//
	// - pgc_detection: PGC educational material
	//
	// example:
	//
	// nickname_detection
	Service *string `json:"Service,omitempty" xml:"Service,omitempty"`
	// The parameter set required for the moderation service. The value is a JSON string.
	//
	// example:
	//
	// {"content":"The map is still dark"}
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
}

func (s TextModerationRequest) String() string {
	return dara.Prettify(s)
}

func (s TextModerationRequest) GoString() string {
	return s.String()
}

func (s *TextModerationRequest) GetService() *string {
	return s.Service
}

func (s *TextModerationRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *TextModerationRequest) SetService(v string) *TextModerationRequest {
	s.Service = &v
	return s
}

func (s *TextModerationRequest) SetServiceParameters(v string) *TextModerationRequest {
	s.ServiceParameters = &v
	return s
}

func (s *TextModerationRequest) Validate() error {
	return dara.Validate(s)
}
