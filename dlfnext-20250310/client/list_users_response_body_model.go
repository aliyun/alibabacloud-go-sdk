// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNextPageToken(v string) *ListUsersResponseBody
	GetNextPageToken() *string
	SetUsers(v []*User) *ListUsersResponseBody
	GetUsers() []*User
}

type ListUsersResponseBody struct {
	// The pagination token used to retrieve the next page of results. A null value indicates that the current query has reached the last page of results.
	//
	// example:
	//
	// E8ABEB1C3DB893D16576269017992F57
	NextPageToken *string `json:"nextPageToken,omitempty" xml:"nextPageToken,omitempty"`
	// The list of user information.
	Users []*User `json:"users,omitempty" xml:"users,omitempty" type:"Repeated"`
}

func (s ListUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUsersResponseBody) GoString() string {
	return s.String()
}

func (s *ListUsersResponseBody) GetNextPageToken() *string {
	return s.NextPageToken
}

func (s *ListUsersResponseBody) GetUsers() []*User {
	return s.Users
}

func (s *ListUsersResponseBody) SetNextPageToken(v string) *ListUsersResponseBody {
	s.NextPageToken = &v
	return s
}

func (s *ListUsersResponseBody) SetUsers(v []*User) *ListUsersResponseBody {
	s.Users = v
	return s
}

func (s *ListUsersResponseBody) Validate() error {
	if s.Users != nil {
		for _, item := range s.Users {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
