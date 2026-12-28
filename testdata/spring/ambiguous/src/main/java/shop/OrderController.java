package shop;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/orders")
public class OrderController {

    private final OrderService orderService;
    private final InventoryService inventoryService;
    private final OrderArchive orderArchive;

    public OrderController(OrderService orderService, InventoryService inventoryService,
            OrderArchive orderArchive) {
        this.orderService = orderService;
        this.inventoryService = inventoryService;
        this.orderArchive = orderArchive;
    }

    @PostMapping
    public ResponseEntity<OrderResponse> create(
            @Validated @RequestBody CreateOrderRequest request) {
        inventoryService.reserve(request.item(), request.quantity());
        OrderResponse created = orderService.create(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(created);
    }

    @GetMapping("/{id}")
    public OrderResponse get(
            @PathVariable("id") Long orderId) {
        return orderArchive.require(orderId);
    }
}
