package order

import (
	"aziz.dev/sales/internal/customer"
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID              uuid.UUID
	CustomerID      uuid.UUID
	Customer        *customer.Customer
	Date            time.Time
	Status          string
	Currency        string
	TotalAmount     float32
	BillingAddress  string
	ShippingAddress string
	Items           []*OrderItem
	UpdatedAt       time.Time
}

type OrderItem struct {
	ID        uuid.UUID
	OrderID   uuid.UUID
	Order     *Order
	ProductID uuid.UUID
	Quantity  uint64
	UnitPrice float64
	LineTotal float64
}

/*
@Table(name = "sales_order")
@EntityListeners(AuditingEntityListener.class)
public class Order {
    @Id
    private UUID id;

    @ManyToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "customer_id", nullable = false)
    private Customer customer;

    @CreatedDate
    @Column(name = "order_date", updatable = false)
    private LocalDateTime orderDate;

    @Builder.Default
    @Column(name = "status", nullable = false)
    private String status = "draft";

    @Builder.Default
    @Column(name = "currency", nullable = false, length = 3)
    private String currency = "EGP";

    @Builder.Default
    @Column(name = "total_amount", nullable = false, precision = 19, scale = 4)
    private BigDecimal totalAmount = BigDecimal.ZERO;

    @Column(name = "billing_address", columnDefinition = "TEXT", nullable = false)
    private String billingAddress;

    @Column(name = "shipping_address", columnDefinition = "TEXT", nullable = false)
    private String shippingAddress;

    @Builder.Default
    @OneToMany(mappedBy = "order", cascade = CascadeType.ALL, orphanRemoval = true)
    private List<OrderItem> items = new ArrayList<>();

    @LastModifiedDate
    @Column(nullable = false)
    private LocalDateTime updatedAt;
}

@Table(name = "order_item")
public class OrderItem {
    @Id
    private UUID id;

    @ManyToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "order_id", nullable = false)
    private Order order;

    @Column(name = "product_id", nullable = false)
    private UUID productId;

    @Column(name = "quantity", nullable = false)
    private Integer quantity;

    @Column(name = "unit_price", nullable = false, precision = 19, scale = 4)
    private BigDecimal unitPrice;

    @Column(name = "line_total", insertable = false, updatable = false, nullable = false)
    private BigDecimal lineTotal;
}
*/
