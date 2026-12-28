package com.example.users.repository;

import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.ConcurrentSkipListMap;
import java.util.concurrent.atomic.AtomicLong;

import com.example.users.domain.User;
import org.springframework.stereotype.Repository;

@Repository
public class UserRepository {

    private final Map<Long, User> users = new ConcurrentSkipListMap<>();
    private final AtomicLong sequence = new AtomicLong();

    public List<User> findAll() {
        return List.copyOf(users.values());
    }

    public Optional<User> findById(Long id) {
        return Optional.ofNullable(users.get(id));
    }

    public Optional<User> findByEmail(String email) {
        return users.values().stream()
                .filter(user -> user.email().equalsIgnoreCase(email))
                .findFirst();
    }

    public boolean existsByEmail(String email) {
        return users.values().stream().anyMatch(user -> user.email().equalsIgnoreCase(email));
    }

    public User save(User user) {
        Long id = user.id() != null ? user.id() : sequence.incrementAndGet();
        User stored = new User(id, user.name(), user.email(), user.role());
        users.put(id, stored);
        return stored;
    }

    public void delete(Long id) {
        users.remove(id);
    }
}
