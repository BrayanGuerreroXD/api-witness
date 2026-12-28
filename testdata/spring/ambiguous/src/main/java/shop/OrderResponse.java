package shop;

public record OrderResponse(
        Long id,
        String item,
        int quantity) {
}
