package proxymarket

type tarifType string

const (
	tarifTypeAll tarifType = "all"
)

type proxyType string

const (
	proxyTypeServer   proxyType = "server"
	proxyTypeMobile   proxyType = "mobile"
	proxyTypeResident proxyType = "resident"
)

type getProxyListRequest struct {
	Type      tarifType `json:"type,omitempty"`
	ProxyType proxyType `json:"proxy_type,omitempty"`
	PackageID int64     `json:"package_id,omitempty"`
}

type getProxyListResponse struct {
	List struct {
		Error bool    `json:"error,omitempty"`
		Data  []proxy `json:"data,omitempty"`
	} `json:"list,omitempty"`
}

type proxy struct {
	Login     string `json:"login,omitempty"`
	Password  string `json:"password,omitempty"`
	IP        string `json:"ip,omitempty"`
	HttpPort  string `json:"http_port,omitempty"`
	SocksPort string `json:"socks_port,omitempty"`
	ExpiredAt string `json:"expired_at,omitempty"`
	Country   string `json:"country,omitempty"`
	ProxyType string `json:"proxy_type,omitempty"`
	Comment   string `json:"comment,omitempty"`
}

type proxyPackage struct {
	ID       int64 `json:"id,omitempty"`
	IsActive bool  `json:"is_active,omitempty"`
}

type proxyPackageResponse struct {
	Metadata struct {
		LastPage int64 `json:"lastPage,omitempty"`
	} `json:"metadata,omitempty"`
	Data []proxyPackage `json:"data,omitempty"`
}
