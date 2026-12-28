// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLicenseKeyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetLicenseKeyResponseBodyData) *GetLicenseKeyResponseBody
	GetData() *GetLicenseKeyResponseBodyData
	SetRequestId(v string) *GetLicenseKeyResponseBody
	GetRequestId() *string
}

type GetLicenseKeyResponseBody struct {
	// The access credential details.
	Data *GetLicenseKeyResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 12345678-1234-4ABC-8DEF-1234567890AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetLicenseKeyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLicenseKeyResponseBody) GoString() string {
	return s.String()
}

func (s *GetLicenseKeyResponseBody) GetData() *GetLicenseKeyResponseBodyData {
	return s.Data
}

func (s *GetLicenseKeyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLicenseKeyResponseBody) SetData(v *GetLicenseKeyResponseBodyData) *GetLicenseKeyResponseBody {
	s.Data = v
	return s
}

func (s *GetLicenseKeyResponseBody) SetRequestId(v string) *GetLicenseKeyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLicenseKeyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLicenseKeyResponseBodyData struct {
	// The creation time.
	//
	// example:
	//
	// 2026-12-01T08:00:00.000Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description of the purpose of the access credential. If not specified, null is returned.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Application access credential
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Indicates whether the access credential is the default credential.
	IsDefault *bool `json:"isDefault,omitempty" xml:"isDefault,omitempty"`
	// The name of the access credential. The name is case-sensitive and must be 1 to 32 characters in length.
	//
	// example:
	//
	// prod01
	KeyName *string `json:"keyName,omitempty" xml:"keyName,omitempty"`
	// The plaintext value of the access credential. Keep it secure and avoid writing it to logs.
	//
	// example:
	//
	// example-license-key-****
	LicenseKey *string `json:"licenseKey,omitempty" xml:"licenseKey,omitempty"`
	// The last modified time.
	//
	// example:
	//
	// 2026-12-01T08:00:00.000Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s GetLicenseKeyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetLicenseKeyResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetLicenseKeyResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetLicenseKeyResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetLicenseKeyResponseBodyData) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *GetLicenseKeyResponseBodyData) GetKeyName() *string {
	return s.KeyName
}

func (s *GetLicenseKeyResponseBodyData) GetLicenseKey() *string {
	return s.LicenseKey
}

func (s *GetLicenseKeyResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetLicenseKeyResponseBodyData) SetCreatedAt(v string) *GetLicenseKeyResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetLicenseKeyResponseBodyData) SetDescription(v string) *GetLicenseKeyResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetLicenseKeyResponseBodyData) SetIsDefault(v bool) *GetLicenseKeyResponseBodyData {
	s.IsDefault = &v
	return s
}

func (s *GetLicenseKeyResponseBodyData) SetKeyName(v string) *GetLicenseKeyResponseBodyData {
	s.KeyName = &v
	return s
}

func (s *GetLicenseKeyResponseBodyData) SetLicenseKey(v string) *GetLicenseKeyResponseBodyData {
	s.LicenseKey = &v
	return s
}

func (s *GetLicenseKeyResponseBodyData) SetUpdatedAt(v string) *GetLicenseKeyResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetLicenseKeyResponseBodyData) Validate() error {
	return dara.Validate(s)
}
