// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSummaryTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSummaryTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSummaryTableResponse
	GetStatusCode() *int32
	SetBody(v *GetSummaryTableResponseBody) *GetSummaryTableResponse
	GetBody() *GetSummaryTableResponseBody
}

type GetSummaryTableResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSummaryTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSummaryTableResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSummaryTableResponse) GoString() string {
	return s.String()
}

func (s *GetSummaryTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSummaryTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSummaryTableResponse) GetBody() *GetSummaryTableResponseBody {
	return s.Body
}

func (s *GetSummaryTableResponse) SetHeaders(v map[string]*string) *GetSummaryTableResponse {
	s.Headers = v
	return s
}

func (s *GetSummaryTableResponse) SetStatusCode(v int32) *GetSummaryTableResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSummaryTableResponse) SetBody(v *GetSummaryTableResponseBody) *GetSummaryTableResponse {
	s.Body = v
	return s
}

func (s *GetSummaryTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
