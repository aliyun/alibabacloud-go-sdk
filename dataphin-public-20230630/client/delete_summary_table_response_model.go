// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSummaryTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSummaryTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSummaryTableResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSummaryTableResponseBody) *DeleteSummaryTableResponse
	GetBody() *DeleteSummaryTableResponseBody
}

type DeleteSummaryTableResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSummaryTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSummaryTableResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSummaryTableResponse) GoString() string {
	return s.String()
}

func (s *DeleteSummaryTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSummaryTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSummaryTableResponse) GetBody() *DeleteSummaryTableResponseBody {
	return s.Body
}

func (s *DeleteSummaryTableResponse) SetHeaders(v map[string]*string) *DeleteSummaryTableResponse {
	s.Headers = v
	return s
}

func (s *DeleteSummaryTableResponse) SetStatusCode(v int32) *DeleteSummaryTableResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSummaryTableResponse) SetBody(v *DeleteSummaryTableResponseBody) *DeleteSummaryTableResponse {
	s.Body = v
	return s
}

func (s *DeleteSummaryTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
