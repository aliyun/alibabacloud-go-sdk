// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutAlertStrategyRelationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PutAlertStrategyRelationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PutAlertStrategyRelationResponse
	GetStatusCode() *int32
	SetBody(v *PutAlertStrategyRelationResponseBody) *PutAlertStrategyRelationResponse
	GetBody() *PutAlertStrategyRelationResponseBody
}

type PutAlertStrategyRelationResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PutAlertStrategyRelationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PutAlertStrategyRelationResponse) String() string {
	return dara.Prettify(s)
}

func (s PutAlertStrategyRelationResponse) GoString() string {
	return s.String()
}

func (s *PutAlertStrategyRelationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PutAlertStrategyRelationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PutAlertStrategyRelationResponse) GetBody() *PutAlertStrategyRelationResponseBody {
	return s.Body
}

func (s *PutAlertStrategyRelationResponse) SetHeaders(v map[string]*string) *PutAlertStrategyRelationResponse {
	s.Headers = v
	return s
}

func (s *PutAlertStrategyRelationResponse) SetStatusCode(v int32) *PutAlertStrategyRelationResponse {
	s.StatusCode = &v
	return s
}

func (s *PutAlertStrategyRelationResponse) SetBody(v *PutAlertStrategyRelationResponseBody) *PutAlertStrategyRelationResponse {
	s.Body = v
	return s
}

func (s *PutAlertStrategyRelationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
