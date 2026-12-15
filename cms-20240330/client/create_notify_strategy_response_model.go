// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *CreateNotifyStrategyResponseBody) *CreateNotifyStrategyResponse
	GetBody() *CreateNotifyStrategyResponseBody
}

type CreateNotifyStrategyResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *CreateNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateNotifyStrategyResponse) GetBody() *CreateNotifyStrategyResponseBody {
	return s.Body
}

func (s *CreateNotifyStrategyResponse) SetHeaders(v map[string]*string) *CreateNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *CreateNotifyStrategyResponse) SetStatusCode(v int32) *CreateNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateNotifyStrategyResponse) SetBody(v *CreateNotifyStrategyResponseBody) *CreateNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *CreateNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
