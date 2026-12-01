// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStsTokenResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetStsTokenResponseBody
	GetRequestId() *string
	SetStsTokenModel(v *GetStsTokenResponseBodyStsTokenModel) *GetStsTokenResponseBody
	GetStsTokenModel() *GetStsTokenResponseBodyStsTokenModel
}

type GetStsTokenResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// CCF92035-6231-5ABB-930E-1E003C32****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of the temporary identity credential.
	StsTokenModel *GetStsTokenResponseBodyStsTokenModel `json:"StsTokenModel,omitempty" xml:"StsTokenModel,omitempty" type:"Struct"`
}

func (s GetStsTokenResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStsTokenResponseBody) GoString() string {
	return s.String()
}

func (s *GetStsTokenResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStsTokenResponseBody) GetStsTokenModel() *GetStsTokenResponseBodyStsTokenModel {
	return s.StsTokenModel
}

func (s *GetStsTokenResponseBody) SetRequestId(v string) *GetStsTokenResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStsTokenResponseBody) SetStsTokenModel(v *GetStsTokenResponseBodyStsTokenModel) *GetStsTokenResponseBody {
	s.StsTokenModel = v
	return s
}

func (s *GetStsTokenResponseBody) Validate() error {
	if s.StsTokenModel != nil {
		if err := s.StsTokenModel.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStsTokenResponseBodyStsTokenModel struct {
	// The end user ID.
	//
	// example:
	//
	// alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The logon token.
	//
	// example:
	//
	// v185fdd7f6d39fa7861981639366085772e150a390a5bb7b43c4e62440d94fc392b945770e1596cebe90085ce0af4d****
	LoginToken *string `json:"LoginToken,omitempty" xml:"LoginToken,omitempty"`
	// The region where the user profile is stored.
	//
	// example:
	//
	// cn_hangzhou
	ProfileRegion *string `json:"ProfileRegion,omitempty" xml:"ProfileRegion,omitempty"`
	// The logon session ID.
	//
	// example:
	//
	// be4be09e-cd00-4b4c-add7-11b4d8****
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The temporary identity credential.
	//
	// example:
	//
	// sts****
	StsToken *string `json:"StsToken,omitempty" xml:"StsToken,omitempty"`
	// The tenant ID (Alibaba Cloud account UID).
	//
	// example:
	//
	// 105552640689****
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s GetStsTokenResponseBodyStsTokenModel) String() string {
	return dara.Prettify(s)
}

func (s GetStsTokenResponseBodyStsTokenModel) GoString() string {
	return s.String()
}

func (s *GetStsTokenResponseBodyStsTokenModel) GetEndUserId() *string {
	return s.EndUserId
}

func (s *GetStsTokenResponseBodyStsTokenModel) GetLoginToken() *string {
	return s.LoginToken
}

func (s *GetStsTokenResponseBodyStsTokenModel) GetProfileRegion() *string {
	return s.ProfileRegion
}

func (s *GetStsTokenResponseBodyStsTokenModel) GetSessionId() *string {
	return s.SessionId
}

func (s *GetStsTokenResponseBodyStsTokenModel) GetStsToken() *string {
	return s.StsToken
}

func (s *GetStsTokenResponseBodyStsTokenModel) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetStsTokenResponseBodyStsTokenModel) SetEndUserId(v string) *GetStsTokenResponseBodyStsTokenModel {
	s.EndUserId = &v
	return s
}

func (s *GetStsTokenResponseBodyStsTokenModel) SetLoginToken(v string) *GetStsTokenResponseBodyStsTokenModel {
	s.LoginToken = &v
	return s
}

func (s *GetStsTokenResponseBodyStsTokenModel) SetProfileRegion(v string) *GetStsTokenResponseBodyStsTokenModel {
	s.ProfileRegion = &v
	return s
}

func (s *GetStsTokenResponseBodyStsTokenModel) SetSessionId(v string) *GetStsTokenResponseBodyStsTokenModel {
	s.SessionId = &v
	return s
}

func (s *GetStsTokenResponseBodyStsTokenModel) SetStsToken(v string) *GetStsTokenResponseBodyStsTokenModel {
	s.StsToken = &v
	return s
}

func (s *GetStsTokenResponseBodyStsTokenModel) SetTenantId(v int64) *GetStsTokenResponseBodyStsTokenModel {
	s.TenantId = &v
	return s
}

func (s *GetStsTokenResponseBodyStsTokenModel) Validate() error {
	return dara.Validate(s)
}
