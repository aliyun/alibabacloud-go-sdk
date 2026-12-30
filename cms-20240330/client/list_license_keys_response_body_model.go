// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLicenseKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListLicenseKeysResponseBodyData) *ListLicenseKeysResponseBody
	GetData() []*ListLicenseKeysResponseBodyData
	SetMaxResults(v int32) *ListLicenseKeysResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListLicenseKeysResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListLicenseKeysResponseBody
	GetRequestId() *string
}

type ListLicenseKeysResponseBody struct {
	// The list of collection credential metadata in the workspace. The plaintext of the credentials is not included.
	Data []*ListLicenseKeysResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of results to return per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next page.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// fe39a2c1b00f4a0eb7ba4f81d983165d27809294417b4b488f4f099220d31f60
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 12345678-1234-4ABC-8DEF-1234567890AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListLicenseKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLicenseKeysResponseBody) GoString() string {
	return s.String()
}

func (s *ListLicenseKeysResponseBody) GetData() []*ListLicenseKeysResponseBodyData {
	return s.Data
}

func (s *ListLicenseKeysResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLicenseKeysResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLicenseKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLicenseKeysResponseBody) SetData(v []*ListLicenseKeysResponseBodyData) *ListLicenseKeysResponseBody {
	s.Data = v
	return s
}

func (s *ListLicenseKeysResponseBody) SetMaxResults(v int32) *ListLicenseKeysResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListLicenseKeysResponseBody) SetNextToken(v string) *ListLicenseKeysResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListLicenseKeysResponseBody) SetRequestId(v string) *ListLicenseKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLicenseKeysResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLicenseKeysResponseBodyData struct {
	// The time when the credential was created.
	//
	// example:
	//
	// 2026-12-01T08:00:00.000Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description of the collection credential. If no description is provided, null is returned.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Application collection credential
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Indicates whether the credential is the default collection credential.
	IsDefault *bool `json:"isDefault,omitempty" xml:"isDefault,omitempty"`
	// The name of the collection credential. The name is case-sensitive and must be 1 to 32 characters in length.
	//
	// example:
	//
	// prod01
	KeyName *string `json:"keyName,omitempty" xml:"keyName,omitempty"`
	// The time when the credential was last modified.
	//
	// example:
	//
	// 2026-12-01T08:00:00.000Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListLicenseKeysResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListLicenseKeysResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListLicenseKeysResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListLicenseKeysResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *ListLicenseKeysResponseBodyData) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *ListLicenseKeysResponseBodyData) GetKeyName() *string {
	return s.KeyName
}

func (s *ListLicenseKeysResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListLicenseKeysResponseBodyData) SetCreatedAt(v string) *ListLicenseKeysResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *ListLicenseKeysResponseBodyData) SetDescription(v string) *ListLicenseKeysResponseBodyData {
	s.Description = &v
	return s
}

func (s *ListLicenseKeysResponseBodyData) SetIsDefault(v bool) *ListLicenseKeysResponseBodyData {
	s.IsDefault = &v
	return s
}

func (s *ListLicenseKeysResponseBodyData) SetKeyName(v string) *ListLicenseKeysResponseBodyData {
	s.KeyName = &v
	return s
}

func (s *ListLicenseKeysResponseBodyData) SetUpdatedAt(v string) *ListLicenseKeysResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *ListLicenseKeysResponseBodyData) Validate() error {
	return dara.Validate(s)
}
