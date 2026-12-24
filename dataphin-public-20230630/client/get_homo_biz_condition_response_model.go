// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHomoBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetHomoBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetHomoBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *GetHomoBizConditionResponseBody) *GetHomoBizConditionResponse
	GetBody() *GetHomoBizConditionResponseBody
}

type GetHomoBizConditionResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetHomoBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetHomoBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetHomoBizConditionResponse) GoString() string {
	return s.String()
}

func (s *GetHomoBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetHomoBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetHomoBizConditionResponse) GetBody() *GetHomoBizConditionResponseBody {
	return s.Body
}

func (s *GetHomoBizConditionResponse) SetHeaders(v map[string]*string) *GetHomoBizConditionResponse {
	s.Headers = v
	return s
}

func (s *GetHomoBizConditionResponse) SetStatusCode(v int32) *GetHomoBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetHomoBizConditionResponse) SetBody(v *GetHomoBizConditionResponseBody) *GetHomoBizConditionResponse {
	s.Body = v
	return s
}

func (s *GetHomoBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
