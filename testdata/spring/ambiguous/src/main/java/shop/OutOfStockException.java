package shop;

public class OutOfStockException extends InventoryException {

    public OutOfStockException(String item) {
        super("out of stock: " + item);
    }
}
