// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDesignLoginTicketForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetModule(v *CreateDesignLoginTicketForPartnerResponseBodyModule) *CreateDesignLoginTicketForPartnerResponseBody
	GetModule() *CreateDesignLoginTicketForPartnerResponseBodyModule
	SetRequestId(v string) *CreateDesignLoginTicketForPartnerResponseBody
	GetRequestId() *string
}

type CreateDesignLoginTicketForPartnerResponseBody struct {
	// The short-term password-free login information for the designer returned when the link is successfully issued.
	Module *CreateDesignLoginTicketForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the current OpenAPI request. This ID is used for log troubleshooting and joint debugging.
	//
	// example:
	//
	// 4F795B1E-6214-4B2F-8D98-308C1CD0A6DA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateDesignLoginTicketForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDesignLoginTicketForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDesignLoginTicketForPartnerResponseBody) GetModule() *CreateDesignLoginTicketForPartnerResponseBodyModule {
	return s.Module
}

func (s *CreateDesignLoginTicketForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDesignLoginTicketForPartnerResponseBody) SetModule(v *CreateDesignLoginTicketForPartnerResponseBodyModule) *CreateDesignLoginTicketForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *CreateDesignLoginTicketForPartnerResponseBody) SetRequestId(v string) *CreateDesignLoginTicketForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDesignLoginTicketForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDesignLoginTicketForPartnerResponseBodyModule struct {
	// The complete HTTPS password-free login URL of the designer workbench, which includes a short-term ticket. This URL is used for direct browser redirection. Do not record the original URL in logs.
	//
	// example:
	//
	// https://workbench.example.com/wxz/launch?website_ticket=demo-only-design-ticket&siteId=WS20261218000000000001
	LoginUrl *string `json:"LoginUrl,omitempty" xml:"LoginUrl,omitempty"`
}

func (s CreateDesignLoginTicketForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s CreateDesignLoginTicketForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *CreateDesignLoginTicketForPartnerResponseBodyModule) GetLoginUrl() *string {
	return s.LoginUrl
}

func (s *CreateDesignLoginTicketForPartnerResponseBodyModule) SetLoginUrl(v string) *CreateDesignLoginTicketForPartnerResponseBodyModule {
	s.LoginUrl = &v
	return s
}

func (s *CreateDesignLoginTicketForPartnerResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
