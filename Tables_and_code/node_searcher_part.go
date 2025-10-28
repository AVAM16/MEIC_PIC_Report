for _, cctp_addr := range cctp_addrs {
	// existing code omitted for brevity
	currentBlock := startBlock
	for currentBlock <= latestBlock {
		toBlock := currentBlock + maxBlockRange
		if toBlock > latestBlock {
			toBlock = latestBlock
		}

		query := ethereum.FilterQuery{
			FromBlock: big.NewInt(int64(currentBlock)),
			ToBlock:   big.NewInt(int64(toBlock)),
			Addresses: []common.Address{cctp_addr},
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		logs, err := client.FilterLogs(ctx, query)
		cancel()

		if err != nil {
			// Handle error
		} else if len(logs) > 0 {
			// Process logs
			totalLogs += len(logs)
		}
		currentBlock = toBlock + 1
	}
}
