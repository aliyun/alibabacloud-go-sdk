// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *DeleteBizConditionResponseBody) *DeleteBizConditionResponse
	GetBody() *DeleteBizConditionResponseBody
}

type DeleteBizConditionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteBizConditionResponse) GoString() string {
	return s.String()
}

func (s *DeleteBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteBizConditionResponse) GetBody() *DeleteBizConditionResponseBody {
	return s.Body
}

func (s *DeleteBizConditionResponse) SetHeaders(v map[string]*string) *DeleteBizConditionResponse {
	s.Headers = v
	return s
}

func (s *DeleteBizConditionResponse) SetStatusCode(v int32) *DeleteBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteBizConditionResponse) SetBody(v *DeleteBizConditionResponseBody) *DeleteBizConditionResponse {
	s.Body = v
	return s
}

func (s *DeleteBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
