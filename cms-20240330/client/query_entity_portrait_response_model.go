// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryEntityPortraitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryEntityPortraitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryEntityPortraitResponse
	GetStatusCode() *int32
	SetBody(v *QueryEntityPortraitResponseBody) *QueryEntityPortraitResponse
	GetBody() *QueryEntityPortraitResponseBody
}

type QueryEntityPortraitResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryEntityPortraitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryEntityPortraitResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryEntityPortraitResponse) GoString() string {
	return s.String()
}

func (s *QueryEntityPortraitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryEntityPortraitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryEntityPortraitResponse) GetBody() *QueryEntityPortraitResponseBody {
	return s.Body
}

func (s *QueryEntityPortraitResponse) SetHeaders(v map[string]*string) *QueryEntityPortraitResponse {
	s.Headers = v
	return s
}

func (s *QueryEntityPortraitResponse) SetStatusCode(v int32) *QueryEntityPortraitResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryEntityPortraitResponse) SetBody(v *QueryEntityPortraitResponseBody) *QueryEntityPortraitResponse {
	s.Body = v
	return s
}

func (s *QueryEntityPortraitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
