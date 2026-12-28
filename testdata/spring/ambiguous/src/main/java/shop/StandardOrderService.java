package shop;

import org.springframework.context.annotation.Primary;
import org.springframework.stereotype.Service;

@Primary
@Service
public class StandardOrderService implements OrderService {

    @Override
    public OrderResponse create(CreateOrderRequest request) {
        if (request.quantity() > 50) {
            throw new CreditLimitException();
        }
        return new OrderResponse(1L, request.item(), request.quantity());
    }
}
