package com.example.catalog.api;

import com.example.catalog.support.InvoiceStore;
import com.vendor.billing.Invoice;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequiredArgsConstructor
public class BillingController {

    private final InvoiceStore invoiceStore;

    @GetMapping("/api/invoices/{number}")
    public Invoice invoice(
            @PathVariable String number) {
        return invoiceStore.find(number);
    }
}
