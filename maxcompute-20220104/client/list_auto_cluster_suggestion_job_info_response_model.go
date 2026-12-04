// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionJobInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoClusterSuggestionJobInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoClusterSuggestionJobInfoResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoClusterSuggestionJobInfoResponseBody) *ListAutoClusterSuggestionJobInfoResponse
	GetBody() *ListAutoClusterSuggestionJobInfoResponseBody
}

type ListAutoClusterSuggestionJobInfoResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoClusterSuggestionJobInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoClusterSuggestionJobInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionJobInfoResponse) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionJobInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoClusterSuggestionJobInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoClusterSuggestionJobInfoResponse) GetBody() *ListAutoClusterSuggestionJobInfoResponseBody {
	return s.Body
}

func (s *ListAutoClusterSuggestionJobInfoResponse) SetHeaders(v map[string]*string) *ListAutoClusterSuggestionJobInfoResponse {
	s.Headers = v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponse) SetStatusCode(v int32) *ListAutoClusterSuggestionJobInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponse) SetBody(v *ListAutoClusterSuggestionJobInfoResponseBody) *ListAutoClusterSuggestionJobInfoResponse {
	s.Body = v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
