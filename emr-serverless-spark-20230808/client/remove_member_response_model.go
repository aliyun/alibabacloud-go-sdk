// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveMemberResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveMemberResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveMemberResponse
	GetStatusCode() *int32
	SetBody(v *RemoveMemberResponseBody) *RemoveMemberResponse
	GetBody() *RemoveMemberResponseBody
}

type RemoveMemberResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveMemberResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveMemberResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveMemberResponse) GoString() string {
	return s.String()
}

func (s *RemoveMemberResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveMemberResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveMemberResponse) GetBody() *RemoveMemberResponseBody {
	return s.Body
}

func (s *RemoveMemberResponse) SetHeaders(v map[string]*string) *RemoveMemberResponse {
	s.Headers = v
	return s
}

func (s *RemoveMemberResponse) SetStatusCode(v int32) *RemoveMemberResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveMemberResponse) SetBody(v *RemoveMemberResponseBody) *RemoveMemberResponse {
	s.Body = v
	return s
}

func (s *RemoveMemberResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
