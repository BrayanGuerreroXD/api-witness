package shop;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ControllerAdvice;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.ResponseStatus;

@ControllerAdvice
public class ApiErrors {

    @ExceptionHandler(InventoryException.class)
    public ResponseEntity<Void> inventory(InventoryException error) {
        return ResponseEntity.status(HttpStatus.CONFLICT).build();
    }

    @ExceptionHandler(CreditLimitException.class)
    @ResponseStatus(HttpStatus.PAYMENT_REQUIRED)
    public void creditLimit() {
    }
}
