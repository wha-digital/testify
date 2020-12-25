package main

import (
	"fmt"
	"log"

	resty "git.innovasive.co.th/backend/resty"
	"git.innovasive.co.th/backend/testify"
)

func newRestyclient(url string) *resty.Client {
	return resty.New(url, true)
}

func main() {
	testGet()
	testPOST()
}

func testGet() {
	respBody := map[string]interface{}{
		"foo": "bar",
	}
	c := testify.New().
		Get("/test-get").
		AddHeader("x-auth", "12345678").
		Reply(200).
		BodyJSON(respBody)
	testServer := c.Action()

	defer testServer.Close()

	client := newRestyclient(testServer.URL)

	url := fmt.Sprintf("%s/test-get", client.GetHost())
	resp, err := client.Get(url, nil)
	if err != nil {
		panic(err)
	}

	valMap, err := resty.GetBodyJSON(resp)
	if err != nil {
		panic(err)
	}
	log.Println("result:", valMap)
	log.Println(c.GetHeader())

	/* output */
	// ==============================================================================
	// ~~~ REQUEST ~~~
	// GET  /test-get  HTTP/1.1
	// HOST   : 127.0.0.1:58246
	// HEADERS:
	//         Accept: application/json
	//         Content-Type: application/json
	//         User-Agent: go-resty/2.3.0 (https://github.com/go-resty/resty)
	// BODY   :
	// ***** NO CONTENT *****
	// ------------------------------------------------------------------------------
	// ~~~ RESPONSE ~~~
	// STATUS       : 200 OK
	// PROTO        : HTTP/1.1
	// RECEIVED AT  : 2020-12-25T12:28:44.872941+07:00
	// TIME DURATION: 810.894µs
	// HEADERS      :
	//         Content-Length: 13
	//         Content-Type: text/plain; charset=utf-8
	//         Date: Fri, 25 Dec 2020 05:28:44 GMT
	// BODY         :
	// {"foo":"bar"}
	// ==============================================================================
	// 2020/12/25 12:28:44 result: map[foo:bar]
}

func testPOST() {
	respBody := map[string]interface{}{
		"foo": "bar",
		"foods": []interface{}{
			map[string]interface{}{
				"id":  "1",
				"foo": "bar",
			},
		},
	}
	c := testify.New().
		Post("/test-post").
		AddHeader("x-auth", "12345678").
		Reply(200).
		BodyJSON(respBody)
	testServer := c.Action()

	defer testServer.Close()

	client := newRestyclient(testServer.URL)

	url := fmt.Sprintf("%s/test-post", client.GetHost())
	resp, err := client.Post(url, nil, map[string]string{
		"foo": "bar",
	})
	if err != nil {
		panic(err)
	}

	valMap, err := resty.GetBodyJSON(resp)
	if err != nil {
		panic(err)
	}
	log.Println("result:", valMap)
	log.Println(c.GetHeader())

	/* output */
	// ==============================================================================
	// ~~~ REQUEST ~~~
	// GET  /test-get  HTTP/1.1
	// HOST   : 127.0.0.1:58246
	// HEADERS:
	//         Accept: application/json
	//         Content-Type: application/json
	//         User-Agent: go-resty/2.3.0 (https://github.com/go-resty/resty)
	// BODY   :
	// ***** NO CONTENT *****
	// ------------------------------------------------------------------------------
	// ~~~ RESPONSE ~~~
	// STATUS       : 200 OK
	// PROTO        : HTTP/1.1
	// RECEIVED AT  : 2020-12-25T12:28:44.872941+07:00
	// TIME DURATION: 810.894µs
	// HEADERS      :
	//         Content-Length: 13
	//         Content-Type: text/plain; charset=utf-8
	//         Date: Fri, 25 Dec 2020 05:28:44 GMT
	// BODY         :
	// {"foo":"bar"}
	// ==============================================================================
	// 2020/12/25 12:28:44 result: map[foo:bar]
}
