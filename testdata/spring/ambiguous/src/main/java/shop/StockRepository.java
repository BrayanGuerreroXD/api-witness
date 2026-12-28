package shop;

import org.springframework.stereotype.Repository;

@Repository
public class StockRepository {

    public int available(String item) {
        return item.startsWith("rare-") ? 0 : 1000;
    }
}
