package shop;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

import org.springframework.stereotype.Component;

@Component
public class OrderArchive {

    private final Map<Long, OrderResponse> orders = new ConcurrentHashMap<>();

    public OrderResponse require(Long id) {
        OrderResponse order = orders.get(id);
        if (order == null) {
            throw new OrderNotFoundException();
        }
        return order;
    }
}
