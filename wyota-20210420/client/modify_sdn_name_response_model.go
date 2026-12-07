// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySdnNameResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifySdnNameResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifySdnNameResponse
	GetStatusCode() *int32
	SetBody(v *ModifySdnNameResponseBody) *ModifySdnNameResponse
	GetBody() *ModifySdnNameResponseBody
}

type ModifySdnNameResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifySdnNameResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifySdnNameResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifySdnNameResponse) GoString() string {
	return s.String()
}

func (s *ModifySdnNameResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifySdnNameResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifySdnNameResponse) GetBody() *ModifySdnNameResponseBody {
	return s.Body
}

func (s *ModifySdnNameResponse) SetHeaders(v map[string]*string) *ModifySdnNameResponse {
	s.Headers = v
	return s
}

func (s *ModifySdnNameResponse) SetStatusCode(v int32) *ModifySdnNameResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifySdnNameResponse) SetBody(v *ModifySdnNameResponseBody) *ModifySdnNameResponse {
	s.Body = v
	return s
}

func (s *ModifySdnNameResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
