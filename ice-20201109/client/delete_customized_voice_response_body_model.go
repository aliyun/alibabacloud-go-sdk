// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomizedVoiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DeleteCustomizedVoiceResponseBodyData) *DeleteCustomizedVoiceResponseBody
	GetData() *DeleteCustomizedVoiceResponseBodyData
	SetRequestId(v string) *DeleteCustomizedVoiceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteCustomizedVoiceResponseBody
	GetSuccess() *bool
}

type DeleteCustomizedVoiceResponseBody struct {
	// The response data.
	//
	// example:
	//
	// {"VoiceId": "Voice-HHbRLBAlZ"}
	Data *DeleteCustomizedVoiceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// ******3B-0E1A-586A-AC29-742247******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful.
	//
	// - true: The call succeeded.
	//
	// - false: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteCustomizedVoiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomizedVoiceResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCustomizedVoiceResponseBody) GetData() *DeleteCustomizedVoiceResponseBodyData {
	return s.Data
}

func (s *DeleteCustomizedVoiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteCustomizedVoiceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteCustomizedVoiceResponseBody) SetData(v *DeleteCustomizedVoiceResponseBodyData) *DeleteCustomizedVoiceResponseBody {
	s.Data = v
	return s
}

func (s *DeleteCustomizedVoiceResponseBody) SetRequestId(v string) *DeleteCustomizedVoiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteCustomizedVoiceResponseBody) SetSuccess(v bool) *DeleteCustomizedVoiceResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteCustomizedVoiceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteCustomizedVoiceResponseBodyData struct {
	// The ID of the deleted voice clone.
	//
	// example:
	//
	// Voice-HHbRLBAlZ
	VoiceId *string `json:"VoiceId,omitempty" xml:"VoiceId,omitempty"`
}

func (s DeleteCustomizedVoiceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomizedVoiceResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteCustomizedVoiceResponseBodyData) GetVoiceId() *string {
	return s.VoiceId
}

func (s *DeleteCustomizedVoiceResponseBodyData) SetVoiceId(v string) *DeleteCustomizedVoiceResponseBodyData {
	s.VoiceId = &v
	return s
}

func (s *DeleteCustomizedVoiceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
