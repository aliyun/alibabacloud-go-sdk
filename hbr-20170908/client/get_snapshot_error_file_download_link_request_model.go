// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSnapshotErrorFileDownloadLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientId(v string) *GetSnapshotErrorFileDownloadLinkRequest
	GetClientId() *string
	SetErrorFile(v string) *GetSnapshotErrorFileDownloadLinkRequest
	GetErrorFile() *string
	SetToken(v string) *GetSnapshotErrorFileDownloadLinkRequest
	GetToken() *string
	SetVaultId(v string) *GetSnapshotErrorFileDownloadLinkRequest
	GetVaultId() *string
}

type GetSnapshotErrorFileDownloadLinkRequest struct {
	// The ID of the backup client. Optional.
	//
	// example:
	//
	// c-000***o48
	ClientId *string `json:"ClientId,omitempty" xml:"ClientId,omitempty"`
	// The file that records backup failure information, including information about partially completed backups. Set the value to the ErrorFile field returned by operations such as ListSnapshots. The value is typically the backup job ID with a .csv suffix. Temporary report files that start with temp/ are also supported.
	//
	// example:
	//
	// job-000***gb6_0.csv
	ErrorFile *string `json:"ErrorFile,omitempty" xml:"ErrorFile,omitempty"`
	// **[Deprecated]*	- Do not specify this parameter.
	//
	// example:
	//
	// Deprecated
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
	// The ID of the backup vault. Optional.
	//
	// example:
	//
	// v-000***jtz
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
}

func (s GetSnapshotErrorFileDownloadLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSnapshotErrorFileDownloadLinkRequest) GoString() string {
	return s.String()
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) GetClientId() *string {
	return s.ClientId
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) GetErrorFile() *string {
	return s.ErrorFile
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) SetClientId(v string) *GetSnapshotErrorFileDownloadLinkRequest {
	s.ClientId = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) SetErrorFile(v string) *GetSnapshotErrorFileDownloadLinkRequest {
	s.ErrorFile = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) SetToken(v string) *GetSnapshotErrorFileDownloadLinkRequest {
	s.Token = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) SetVaultId(v string) *GetSnapshotErrorFileDownloadLinkRequest {
	s.VaultId = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkRequest) Validate() error {
	return dara.Validate(s)
}
