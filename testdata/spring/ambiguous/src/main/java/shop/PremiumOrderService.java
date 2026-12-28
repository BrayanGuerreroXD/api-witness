package shop;

import org.springframework.context.annotation.Profile;
import org.springframework.stereotype.Service;

@Profile("premium")
@Service
public class PremiumOrderService implements OrderService {

    @Override
    public OrderResponse create(CreateOrderRequest request) {
        return new OrderResponse(2L, request.item(), request.quantity());
    }
}
