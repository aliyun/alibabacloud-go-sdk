// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionSummaryByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStorageSuggestionSummaryByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStorageSuggestionSummaryByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetStorageSuggestionSummaryByProjectResponseBody) *GetStorageSuggestionSummaryByProjectResponse
	GetBody() *GetStorageSuggestionSummaryByProjectResponseBody
}

type GetStorageSuggestionSummaryByProjectResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStorageSuggestionSummaryByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStorageSuggestionSummaryByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStorageSuggestionSummaryByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStorageSuggestionSummaryByProjectResponse) GetBody() *GetStorageSuggestionSummaryByProjectResponseBody {
	return s.Body
}

func (s *GetStorageSuggestionSummaryByProjectResponse) SetHeaders(v map[string]*string) *GetStorageSuggestionSummaryByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponse) SetStatusCode(v int32) *GetStorageSuggestionSummaryByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponse) SetBody(v *GetStorageSuggestionSummaryByProjectResponseBody) *GetStorageSuggestionSummaryByProjectResponse {
	s.Body = v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
