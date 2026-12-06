// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveAppLoginMethodResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveAppLoginMethodResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveAppLoginMethodResponse
	GetStatusCode() *int32
	SetBody(v *RemoveAppLoginMethodResponseBody) *RemoveAppLoginMethodResponse
	GetBody() *RemoveAppLoginMethodResponseBody
}

type RemoveAppLoginMethodResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveAppLoginMethodResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveAppLoginMethodResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveAppLoginMethodResponse) GoString() string {
	return s.String()
}

func (s *RemoveAppLoginMethodResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveAppLoginMethodResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveAppLoginMethodResponse) GetBody() *RemoveAppLoginMethodResponseBody {
	return s.Body
}

func (s *RemoveAppLoginMethodResponse) SetHeaders(v map[string]*string) *RemoveAppLoginMethodResponse {
	s.Headers = v
	return s
}

func (s *RemoveAppLoginMethodResponse) SetStatusCode(v int32) *RemoveAppLoginMethodResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveAppLoginMethodResponse) SetBody(v *RemoveAppLoginMethodResponseBody) *RemoveAppLoginMethodResponse {
	s.Body = v
	return s
}

func (s *RemoveAppLoginMethodResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
