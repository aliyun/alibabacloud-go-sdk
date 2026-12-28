// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertStrategyRelationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAlertStrategyRelationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAlertStrategyRelationResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAlertStrategyRelationResponseBody) *DeleteAlertStrategyRelationResponse
	GetBody() *DeleteAlertStrategyRelationResponseBody
}

type DeleteAlertStrategyRelationResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAlertStrategyRelationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAlertStrategyRelationResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertStrategyRelationResponse) GoString() string {
	return s.String()
}

func (s *DeleteAlertStrategyRelationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAlertStrategyRelationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAlertStrategyRelationResponse) GetBody() *DeleteAlertStrategyRelationResponseBody {
	return s.Body
}

func (s *DeleteAlertStrategyRelationResponse) SetHeaders(v map[string]*string) *DeleteAlertStrategyRelationResponse {
	s.Headers = v
	return s
}

func (s *DeleteAlertStrategyRelationResponse) SetStatusCode(v int32) *DeleteAlertStrategyRelationResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAlertStrategyRelationResponse) SetBody(v *DeleteAlertStrategyRelationResponseBody) *DeleteAlertStrategyRelationResponse {
	s.Body = v
	return s
}

func (s *DeleteAlertStrategyRelationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
