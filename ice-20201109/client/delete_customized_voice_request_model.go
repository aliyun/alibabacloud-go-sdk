// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomizedVoiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetVoiceId(v string) *DeleteCustomizedVoiceRequest
	GetVoiceId() *string
}

type DeleteCustomizedVoiceRequest struct {
	// The ID of the voice clone to delete.
	//
	// This parameter is required.
	//
	// example:
	//
	// Voice-HHbRLBAlZ
	VoiceId *string `json:"VoiceId,omitempty" xml:"VoiceId,omitempty"`
}

func (s DeleteCustomizedVoiceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomizedVoiceRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomizedVoiceRequest) GetVoiceId() *string {
	return s.VoiceId
}

func (s *DeleteCustomizedVoiceRequest) SetVoiceId(v string) *DeleteCustomizedVoiceRequest {
	s.VoiceId = &v
	return s
}

func (s *DeleteCustomizedVoiceRequest) Validate() error {
	return dara.Validate(s)
}
