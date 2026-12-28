// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneNamespacesNamespaceCloneContextRenamedMetaDataValue interface {
	dara.Model
	String() string
	GoString() string
	SetOriginalName(v string) *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue
	GetOriginalName() *string
	SetNewName(v string) *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue
	GetNewName() *string
}

type CloneNamespacesNamespaceCloneContextRenamedMetaDataValue struct {
	// The original name of the metadata object.
	//
	// example:
	//
	// example-catalog
	OriginalName *string `json:"OriginalName,omitempty" xml:"OriginalName,omitempty"`
	// The new name of the metadata object in the target project namespace.
	//
	// example:
	//
	// example-catalog-copy
	NewName *string `json:"NewName,omitempty" xml:"NewName,omitempty"`
}

func (s CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) String() string {
	return dara.Prettify(s)
}

func (s CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) GoString() string {
	return s.String()
}

func (s *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) GetOriginalName() *string {
	return s.OriginalName
}

func (s *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) GetNewName() *string {
	return s.NewName
}

func (s *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) SetOriginalName(v string) *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue {
	s.OriginalName = &v
	return s
}

func (s *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) SetNewName(v string) *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue {
	s.NewName = &v
	return s
}

func (s *CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) Validate() error {
	return dara.Validate(s)
}
