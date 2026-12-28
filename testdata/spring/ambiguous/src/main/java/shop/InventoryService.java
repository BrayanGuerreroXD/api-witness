package shop;

import org.springframework.stereotype.Service;

@Service
public class InventoryService {

    private final StockRepository stockRepository;

    public InventoryService(StockRepository stockRepository) {
        this.stockRepository = stockRepository;
    }

    public void reserve(String item, int quantity) {
        if (stockRepository.available(item) < quantity) {
            throw new OutOfStockException(item);
        }
    }
}
