package api

import "io"

// Checksums are the checksums of a database file.
type Checksums struct {
	MD5    string `json:"md5"`
	SHA1   string `json:"sha1"`
	SHA256 string `json:"sha256"`
}

// DownloadDatabase downloads a database file, given by its path under /data,
// e.g. "free/country.mmdb". The caller must close the returned reader.
func (c *Client) DownloadDatabase(file string) (io.ReadCloser, error) {
	res, err := c.get(c.SiteURL + "/data/" + file)
	if err != nil {
		return nil, err
	}

	return res.Body, nil
}

// DatabaseChecksums returns the checksums of a database file, given by its
// path under /data like for DownloadDatabase.
func (c *Client) DatabaseChecksums(file string) (*Checksums, error) {
	var answer struct {
		Checksums Checksums `json:"checksums"`
	}
	if err := c.getJSON(c.SiteURL+"/data/"+file+"/checksums", &answer); err != nil {
		return nil, err
	}

	return &answer.Checksums, nil
}
