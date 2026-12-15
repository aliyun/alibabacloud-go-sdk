// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDesignLoginTicketForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDesignLoginTicketForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDesignLoginTicketForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *CreateDesignLoginTicketForPartnerResponseBody) *CreateDesignLoginTicketForPartnerResponse
	GetBody() *CreateDesignLoginTicketForPartnerResponseBody
}

type CreateDesignLoginTicketForPartnerResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDesignLoginTicketForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDesignLoginTicketForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDesignLoginTicketForPartnerResponse) GoString() string {
	return s.String()
}

func (s *CreateDesignLoginTicketForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDesignLoginTicketForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDesignLoginTicketForPartnerResponse) GetBody() *CreateDesignLoginTicketForPartnerResponseBody {
	return s.Body
}

func (s *CreateDesignLoginTicketForPartnerResponse) SetHeaders(v map[string]*string) *CreateDesignLoginTicketForPartnerResponse {
	s.Headers = v
	return s
}

func (s *CreateDesignLoginTicketForPartnerResponse) SetStatusCode(v int32) *CreateDesignLoginTicketForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDesignLoginTicketForPartnerResponse) SetBody(v *CreateDesignLoginTicketForPartnerResponseBody) *CreateDesignLoginTicketForPartnerResponse {
	s.Body = v
	return s
}

func (s *CreateDesignLoginTicketForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
