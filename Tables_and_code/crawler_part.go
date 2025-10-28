func generateLayerZeroData(limit int, appId string) []byte {
	var apiURL = "https://scan.layerzero-api.com/v1/"
	// check api status
	openAPIURL := fmt.Sprintf("%s/openapi", apiURL)
	req, err := http.NewRequest("GET", openAPIURL, nil)
	// handle errors ...
	res, err := http.DefaultClient.Do(req)
	// handle errors and check if api is up ...
	// get transactions for the specified appId
	txURL := fmt.Sprintf("%smessages/latest?limit=%d&srcOrDstOAppId=%s", apiURL, limit, appId)
	req, err = http.NewRequest("GET", txURL, nil)
	// handle errors ...
	res, err = http.DefaultClient.Do(req)
	// handle errors ...
	body, err := io.ReadAll(res.Body)
	// handle errors ...
	return body
}