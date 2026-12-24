// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDatabaseListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddDatabaseListRequest
	GetClientToken() *string
	SetDatabaseString(v string) *AddDatabaseListRequest
	GetDatabaseString() *string
}

type AddDatabaseListRequest struct {
	// The client token that is used to ensure the idempotence of the request. The client generates the token. The token must be unique across different requests, is case-sensitive, and can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// ETnLKlblzczshOTUbOCzxxxx
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The information about the databases to be added.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"host":"127.0.0.1","port":"3306","gatewayId":"dg-xsdasdasdas****"}]
	DatabaseString *string `json:"DatabaseString,omitempty" xml:"DatabaseString,omitempty"`
}

func (s AddDatabaseListRequest) String() string {
	return dara.Prettify(s)
}

func (s AddDatabaseListRequest) GoString() string {
	return s.String()
}

func (s *AddDatabaseListRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddDatabaseListRequest) GetDatabaseString() *string {
	return s.DatabaseString
}

func (s *AddDatabaseListRequest) SetClientToken(v string) *AddDatabaseListRequest {
	s.ClientToken = &v
	return s
}

func (s *AddDatabaseListRequest) SetDatabaseString(v string) *AddDatabaseListRequest {
	s.DatabaseString = &v
	return s
}

func (s *AddDatabaseListRequest) Validate() error {
	return dara.Validate(s)
}
