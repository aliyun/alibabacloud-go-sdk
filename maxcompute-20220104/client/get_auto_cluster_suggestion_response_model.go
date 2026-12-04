// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterSuggestionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoClusterSuggestionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoClusterSuggestionResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoClusterSuggestionResponseBody) *GetAutoClusterSuggestionResponse
	GetBody() *GetAutoClusterSuggestionResponseBody
}

type GetAutoClusterSuggestionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoClusterSuggestionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoClusterSuggestionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterSuggestionResponse) GoString() string {
	return s.String()
}

func (s *GetAutoClusterSuggestionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoClusterSuggestionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoClusterSuggestionResponse) GetBody() *GetAutoClusterSuggestionResponseBody {
	return s.Body
}

func (s *GetAutoClusterSuggestionResponse) SetHeaders(v map[string]*string) *GetAutoClusterSuggestionResponse {
	s.Headers = v
	return s
}

func (s *GetAutoClusterSuggestionResponse) SetStatusCode(v int32) *GetAutoClusterSuggestionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoClusterSuggestionResponse) SetBody(v *GetAutoClusterSuggestionResponseBody) *GetAutoClusterSuggestionResponse {
	s.Body = v
	return s
}

func (s *GetAutoClusterSuggestionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
