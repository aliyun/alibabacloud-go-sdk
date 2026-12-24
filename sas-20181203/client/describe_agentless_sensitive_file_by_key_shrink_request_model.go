// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAgentlessSensitiveFileByKeyShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetCurrentPage() *int32
	SetImageUuid(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetImageUuid() *string
	SetInstanceId(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetInstanceId() *string
	SetPageSize(v int32) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetPageSize() *int32
	SetRemark(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetScanRangeShrink(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetScanRangeShrink() *string
	SetSensitiveFileKey(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetSensitiveFileKey() *string
	SetStatus(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest
	GetStatus() *string
}

type DescribeAgentlessSensitiveFileByKeyShrinkRequest struct {
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The UUID of the scanned asset. You can obtain the UUID from the Server Assets and Cloud Services pages. In the server security detection scenario, this parameter specifies the UUID of the scanned server. In the snapshot security detection and custom image security detection scenarios, this parameter specifies the ID of the scanned image or snapshot.
	//
	// example:
	//
	// 06293273b67d19516cfcc712194f****
	ImageUuid *string `json:"ImageUuid,omitempty" xml:"ImageUuid,omitempty"`
	// The instance ID of the asset to query. You can obtain this ID from the Scan Target section on the Details page of Node Management.
	//
	// example:
	//
	// i-bp1fu4aqltf1huhc****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries to return on each page in a paged query. The default number of entries per page in paging is 20. If the PageSize parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for the PageSize parameter.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The name or IP address of the asset.
	//
	// example:
	//
	// 1.2.XX.XX
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The scan ranges.
	ScanRangeShrink *string `json:"ScanRange,omitempty" xml:"ScanRange,omitempty"`
	// The type of the sensitive file. Valid values:
	//
	// - **npm_token**: NPM access token.
	//
	// - **ftp_cfg**: FTP configuration.
	//
	// - **google_oauth_key**: Google OAuth key.
	//
	// - **planetscale_passwd**: PlanetScale password.
	//
	// - **github_ssh_key**: GitHub SSH key.
	//
	// - **msbuild_publish_profile**: MSBuild publish profile.
	//
	// - **fastly_cdn_token**: Fastly CDN token.
	//
	// - **ssh_private_key**: SSH private key.
	//
	// - **aws_cli**: AWS CLI credential.
	//
	// - **cpanel_proftpd**: cPanel ProFTPd credential.
	//
	// - **postgresql_passwd**: PostgreSQL password file.
	//
	// - **discord_client_cred**: Discord client credential.
	//
	// - **rails_database**: Rails database configuration.
	//
	// - **aws_access_key**: AWS access key.
	//
	// - **esmtp_cfg**: ESMTP mail server configuration.
	//
	// - **docker_registry_cfg**: Docker image registry configuration.
	//
	// - **pem**: PEM file.
	//
	// - **common_cred**: Common credential.
	//
	// - **sftp_cfg**: SFTP connection configuration.
	//
	// - **grafana_token**: Grafana token.
	//
	// - **slack_token**: Slack token.
	//
	// - **ec_private_key**: EC private key.
	//
	// - **pypi_token**: PyPI upload token.
	//
	// - **finicity_token**: Finicity platform token.
	//
	// - **k8s_client_key**: Kubernetes client private key.
	//
	// - **git_cfg**: Git configuration.
	//
	// - **django_key**: Django key.
	//
	// - **jenkins_ssh**: Jenkins SSH configuration file.
	//
	// - **openssh_private_key**: OpenSSH private key.
	//
	// - **square_oauth**: Square OAuth credential.
	//
	// - **typeform_token**: Typeform token.
	//
	// - **common_database_cfg**: Common database connection configuration.
	//
	// - **wordpress_database_cfg**: WordPress database configuration.
	//
	// - **googlecloud_api_key**: Google Cloud API key.
	//
	// - **vscode_sftp**: VSCode SFTP configuration.
	//
	// - **apache_htpasswd**: Apache htpasswd file.
	//
	// - **planetscale_token**: PlanetScale token.
	//
	// - **contentful_preview_token**: Contentful preview token.
	//
	// - **php_database_cfg**: PHP application database password.
	//
	// - **atom_remote_sync**: Atom remote sync configuration.
	//
	// - **aws_session_token**: AWS session token.
	//
	// - **atom_sftp_cfg**: Atom SFTP configuration.
	//
	// - **asana_client_private_key**: Asana project management platform client key.
	//
	// - **tencentcloud_ak**: Tencent Cloud SecretId.
	//
	// - **rsa_private_key**: RSA private key.
	//
	// - **github_personal_token**: GitHub personal access token.
	//
	// - **pgp**: PGP encrypted file.
	//
	// - **stripe_skpk**: Stripe secret key.
	//
	// - **square_token**: Square access token.
	//
	// - **rails_carrierwave**: Rails Carrierwave file upload credential.
	//
	// - **dbeaver_database_cfg**: DBeaver database configuration.
	//
	// - **robomongo_cred**: Robomongo credential.
	//
	// - **github_oauth_token**: GitHub OAuth access token.
	//
	// - **pulumi_token**: Pulumi token.
	//
	// - **ventrilo_voip**: Ventrilo VoIP server configuration.
	//
	// - **macos_keychain**: macOS keychain.
	//
	// - **amazon_mws_token**: Amazon MWS token.
	//
	// - **dynatrace_token**: Dynatrace token.
	//
	// - **java_keystore**: Java keystore.
	//
	// - **microsoft_sdf**: Microsoft SQL CE database.
	//
	// - **kubernetes_dashboard_cred**: Kubernetes Dashboard user credential.
	//
	// - **atlassian_token**: Atlassian token.
	//
	// - **rdp**: Remote Desktop Protocol (RDP) connection file.
	//
	// - **mailgun_key**: Mailgun webhook signing key.
	//
	// - **mailchimp_api_key**: Mailchimp API key.
	//
	// - **netrc_cfg**: .netrc configuration file.
	//
	// - **openvpn_cfg**: OpenVPN client configuration.
	//
	// - **github_refresh_token**: GitHub refresh token.
	//
	// - **salesforce**: Salesforce credential.
	//
	// - **sendinblue**: Sendinblue token.
	//
	// - **pkcs_private_key**: PKCS#12 key.
	//
	// - **rubyonrails_passwd**: Ruby on Rails password file.
	//
	// - **filezilla_ftp**: FileZilla FTP configuration.
	//
	// - **databricks_token**: Databricks token.
	//
	// - **gitLab_personal_token**: GitLab personal access token.
	//
	// - **rails_master_key**: Rails master key.
	//
	// - **sqlite**: SQLite3/SQLite database.
	//
	// - **firefox_logins**: Firefox logins configuration.
	//
	// - **mailgun_private_token**: Mailgun private token.
	//
	// - **joomla_cfg**: Joomla configuration.
	//
	// - **hashicorp_terraform_token**: HashiCorp Terraform token.
	//
	// - **jetbrains_ides**: JetBrains IDEs configuration.
	//
	// - **heroku_api_key**: Heroku API key.
	//
	// - **messagebird_token**: MessageBird token.
	//
	// - **github_app_token**: GitHub App token.
	//
	// - **hashicorp_vault_token**: HashiCorp Vault token.
	//
	// - **pgp_private_key**: PGP private key.
	//
	// - **sshpasswd**: SSH password.
	//
	// - **huaweicloud_ak**: Huawei Cloud secret access key.
	//
	// - **aws_s3cmd**: AWS S3cmd configuration.
	//
	// - **php_config**: PHP configuration.
	//
	// - **common_private_key**: Common private key type.
	//
	// - **microsoft_mdf**: Microsoft SQL database.
	//
	// - **mediawiki_cfg**: MediaWiki configuration.
	//
	// - **jenkins_cred**: Jenkins credential.
	//
	// - **rubygems_cred**: RubyGems credential.
	//
	// - **clojars_token**: Clojars token.
	//
	// - **phoenix_web_passwd**: Phoenix web credential.
	//
	// - **puttygen_private_key**: PuTTYgen private key.
	//
	// - **google_oauth_token**: Google OAuth access token.
	//
	// - **rubyonrails_cfg**: Ruby on Rails database configuration.
	//
	// - **lob_api_key**: Lob API key.
	//
	// - **pkcs_cred**: PKCS#12 certificate.
	//
	// - **otr_private_key**: OTR private key.
	//
	// - **contentful_delivery_token**: Contentful delivery token.
	//
	// - **digital_ocean_tugboat**: DigitalOcean Tugboat configuration.
	//
	// - **dsa_private_key**: DSA private key.
	//
	// - **rails_app_token**: Rails app token.
	//
	// - **git_cred**: Git user credential.
	//
	// - **newrelic_api_key**: New Relic user API key.
	//
	// - **github_hub**: Hub configuration that stores GitHub tokens.
	//
	// - **rubygem**: RubyGems token.
	//
	// > This parameter is required. If this parameter is not provided, the API returns HTTP 400 and the error code -101.
	//
	// example:
	//
	// sshpasswd
	SensitiveFileKey *string `json:"SensitiveFileKey,omitempty" xml:"SensitiveFileKey,omitempty"`
	// The fix status of the baseline risk. Valid values:
	//
	// - **0**: Unfixed.
	//
	// - **1**: Fixed.
	//
	// example:
	//
	// 0
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeAgentlessSensitiveFileByKeyShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAgentlessSensitiveFileByKeyShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetImageUuid() *string {
	return s.ImageUuid
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetScanRangeShrink() *string {
	return s.ScanRangeShrink
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetSensitiveFileKey() *string {
	return s.SensitiveFileKey
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetCurrentPage(v int32) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetImageUuid(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.ImageUuid = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetInstanceId(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetPageSize(v int32) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetRemark(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.Remark = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetResourceDirectoryAccountId(v int64) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetScanRangeShrink(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.ScanRangeShrink = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetSensitiveFileKey(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.SensitiveFileKey = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) SetStatus(v string) *DescribeAgentlessSensitiveFileByKeyShrinkRequest {
	s.Status = &v
	return s
}

func (s *DescribeAgentlessSensitiveFileByKeyShrinkRequest) Validate() error {
	return dara.Validate(s)
}
