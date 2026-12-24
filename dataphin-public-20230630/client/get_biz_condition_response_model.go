// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *GetBizConditionResponseBody) *GetBizConditionResponse
	GetBody() *GetBizConditionResponseBody
}

type GetBizConditionResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionResponse) GoString() string {
	return s.String()
}

func (s *GetBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetBizConditionResponse) GetBody() *GetBizConditionResponseBody {
	return s.Body
}

func (s *GetBizConditionResponse) SetHeaders(v map[string]*string) *GetBizConditionResponse {
	s.Headers = v
	return s
}

func (s *GetBizConditionResponse) SetStatusCode(v int32) *GetBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetBizConditionResponse) SetBody(v *GetBizConditionResponseBody) *GetBizConditionResponse {
	s.Body = v
	return s
}

func (s *GetBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
