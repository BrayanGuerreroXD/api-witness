package com.example.catalog.support;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

import com.vendor.billing.Invoice;
import org.springframework.stereotype.Component;

@Component
public class InvoiceStore {

    private final Map<String, Invoice> invoices = new ConcurrentHashMap<>();

    public Invoice find(String number) {
        return invoices.get(number);
    }
}
