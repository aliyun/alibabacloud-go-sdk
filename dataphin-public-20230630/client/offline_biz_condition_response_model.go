// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OfflineBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OfflineBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *OfflineBizConditionResponseBody) *OfflineBizConditionResponse
	GetBody() *OfflineBizConditionResponseBody
}

type OfflineBizConditionResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OfflineBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OfflineBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s OfflineBizConditionResponse) GoString() string {
	return s.String()
}

func (s *OfflineBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OfflineBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OfflineBizConditionResponse) GetBody() *OfflineBizConditionResponseBody {
	return s.Body
}

func (s *OfflineBizConditionResponse) SetHeaders(v map[string]*string) *OfflineBizConditionResponse {
	s.Headers = v
	return s
}

func (s *OfflineBizConditionResponse) SetStatusCode(v int32) *OfflineBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *OfflineBizConditionResponse) SetBody(v *OfflineBizConditionResponseBody) *OfflineBizConditionResponse {
	s.Body = v
	return s
}

func (s *OfflineBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
