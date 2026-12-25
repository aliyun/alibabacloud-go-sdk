// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListingImagesGenerationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListingImagesGenerationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListingImagesGenerationResponse
	GetStatusCode() *int32
	SetBody(v *ListingImagesGenerationResponseBody) *ListingImagesGenerationResponse
	GetBody() *ListingImagesGenerationResponseBody
}

type ListingImagesGenerationResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListingImagesGenerationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListingImagesGenerationResponse) String() string {
	return dara.Prettify(s)
}

func (s ListingImagesGenerationResponse) GoString() string {
	return s.String()
}

func (s *ListingImagesGenerationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListingImagesGenerationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListingImagesGenerationResponse) GetBody() *ListingImagesGenerationResponseBody {
	return s.Body
}

func (s *ListingImagesGenerationResponse) SetHeaders(v map[string]*string) *ListingImagesGenerationResponse {
	s.Headers = v
	return s
}

func (s *ListingImagesGenerationResponse) SetStatusCode(v int32) *ListingImagesGenerationResponse {
	s.StatusCode = &v
	return s
}

func (s *ListingImagesGenerationResponse) SetBody(v *ListingImagesGenerationResponseBody) *ListingImagesGenerationResponse {
	s.Body = v
	return s
}

func (s *ListingImagesGenerationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
