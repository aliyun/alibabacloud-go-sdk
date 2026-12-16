// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasLeftConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSasLeftConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSasLeftConditionResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSasLeftConditionResponseBody) *DescribeSasLeftConditionResponse
	GetBody() *DescribeSasLeftConditionResponseBody
}

type DescribeSasLeftConditionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSasLeftConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSasLeftConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasLeftConditionResponse) GoString() string {
	return s.String()
}

func (s *DescribeSasLeftConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSasLeftConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSasLeftConditionResponse) GetBody() *DescribeSasLeftConditionResponseBody {
	return s.Body
}

func (s *DescribeSasLeftConditionResponse) SetHeaders(v map[string]*string) *DescribeSasLeftConditionResponse {
	s.Headers = v
	return s
}

func (s *DescribeSasLeftConditionResponse) SetStatusCode(v int32) *DescribeSasLeftConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSasLeftConditionResponse) SetBody(v *DescribeSasLeftConditionResponseBody) *DescribeSasLeftConditionResponse {
	s.Body = v
	return s
}

func (s *DescribeSasLeftConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
