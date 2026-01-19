package web

import (
	"fmt"
	"io"
	"net/http"
)

type HTTPClient struct {
	http.Client
}

func New() *HTTPClient {
	cl := HTTPClient{
		Client: http.Client{},
	}
	return &cl
}

func (cl *HTTPClient) Head(uri string) (http.Header, error) {
	res, err := cl.Client.Head(uri)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	// fmt.Println(res.StatusCode)
	return res.Header, nil
}

func (cl *HTTPClient) Get(uri string, startByte, endByte uint64) (http.Header, []byte, error) {
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%v-%v", startByte, endByte))
	res, err := cl.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	// fmt.Println(res.StatusCode)

	b, err := io.ReadAll(res.Body)
	return res.Header, b, err
}
