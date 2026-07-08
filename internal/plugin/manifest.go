package plugin

type PluginManifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author"`
	Version     string `json:"version"`
	APIVersion  string `json:"api_version"`
	Description string `json:"description,omitempty"`
	SHA512      string `json:"sha512,omitempty"`
	ArchiveURL  string `json:"archive_url,omitempty"`
	ManifestURL string `json:"manifest_url,omitempty"`
}

type RemoteManifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author"`
	Version     string `json:"version"`
	APIVersion  string `json:"api_version"`
	Description string `json:"description,omitempty"`
	SHA512      string `json:"sha512"`
	Archive     string `json:"archive"`
}

type InstalledPlugin struct {
	Manifest PluginManifest
	Dir      string
}

type RepoConfig struct {
	Label string
	URL   string
}

type ErrEngineDisabled struct{}

func (e *ErrEngineDisabled) Error() string { return "plugin engine is disabled" }

func (m *PluginManifest) DirName() string {
	return m.ID
}

func (m *PluginManifest) FileName() string {
	return m.ID + ".tengo"
}
