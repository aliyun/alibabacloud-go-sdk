// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *GetNotifyStrategyResponseBody) *GetNotifyStrategyResponse
	GetBody() *GetNotifyStrategyResponseBody
}

type GetNotifyStrategyResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s GetNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *GetNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetNotifyStrategyResponse) GetBody() *GetNotifyStrategyResponseBody {
	return s.Body
}

func (s *GetNotifyStrategyResponse) SetHeaders(v map[string]*string) *GetNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *GetNotifyStrategyResponse) SetStatusCode(v int32) *GetNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *GetNotifyStrategyResponse) SetBody(v *GetNotifyStrategyResponseBody) *GetNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *GetNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
