// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteNotifyStrategyResponseBody) *DeleteNotifyStrategyResponse
	GetBody() *DeleteNotifyStrategyResponseBody
}

type DeleteNotifyStrategyResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *DeleteNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteNotifyStrategyResponse) GetBody() *DeleteNotifyStrategyResponseBody {
	return s.Body
}

func (s *DeleteNotifyStrategyResponse) SetHeaders(v map[string]*string) *DeleteNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *DeleteNotifyStrategyResponse) SetStatusCode(v int32) *DeleteNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteNotifyStrategyResponse) SetBody(v *DeleteNotifyStrategyResponseBody) *DeleteNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *DeleteNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
