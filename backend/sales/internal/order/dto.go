package order

import (
	"time"

	"github.com/google/uuid"
)

// OrderStats
// public enum OrderStatus {
//     //draft, confirmed, shipped, cancelled
//     DRAFT,
//     CONFIRMED,
//     SHIPPED,
//     CANCELLED,
// }

type CreateRequest struct {
	CustomerID      uuid.UUID
	Currency        string
	BillingAddress  string
	ShippingAddress string
	Items           []LineRequest
}

type LineRequest struct {
	ProductID uuid.UUID
	Quantity  uint
	UnitPrice float64
}

type UpdateItemRequest struct {
	Quantity  uint64
	UnitPrice float64
}

type UpdateRequest struct {
	Currency        string
	BillingAddress  string
	ShippingAddress string
}

type Response struct {
	ID              uuid.UUID
	CustomerID      uuid.UUID
	CustomerName    string
	Date            time.Time
	Status          string
	Currency        string
	TotalAmount     float32
	BillingAddress  string
	ShippingAddress string
	UpdatedAt       time.Time
	Items           []ItemResponse

	/* Placeholder until finance-serivce integration*/
	InvoiceID uuid.UUID
}

type ItemResponse struct {
	ID        uuid.UUID
	ProductID uuid.UUID
	Quantity  uint64
	UnitPrice float64
	LineTotal float64
}

func ToResponse(order Order) Response {
	var itemResponses []ItemResponse
	for _, item := range order.Items {
		itemResponses = append(itemResponses, ItemToResponse(*item))
	}

	var customerName string
	if order.Customer != nil {
		customerName = order.Customer.Name
	}

	return Response{
		ID:              order.ID,
		CustomerID:      order.CustomerID,
		CustomerName:    customerName,
		Date:            order.Date,
		Status:          order.Status,
		Currency:        order.Currency,
		TotalAmount:     order.TotalAmount,
		BillingAddress:  order.BillingAddress,
		ShippingAddress: order.ShippingAddress,
		UpdatedAt:       order.UpdatedAt,
		Items:           itemResponses,
	}
}

func ItemToResponse(item OrderItem) ItemResponse {
	return ItemResponse{
		ID:        item.ID,
		ProductID: item.ProductID,
		Quantity:  item.Quantity,
		UnitPrice: item.UnitPrice,
		LineTotal: item.LineTotal,
	}
}

func FromRequest(request CreateRequest) Order {
	order := Order{
		ID:              uuid.New(),
		CustomerID:      request.CustomerID,
		Date:            time.Now(),
		Status:          "DRAFT",
		Currency:        request.Currency,
		BillingAddress:  request.BillingAddress,
		ShippingAddress: request.ShippingAddress,
		UpdatedAt:       time.Now(),
	}
	if order.Currency == "" {
		order.Currency = "EGP"
	}
	return order
}

func LineFromRequest(request LineRequest, orderID uuid.UUID) OrderItem {
	return OrderItem{
		ID:        uuid.New(),
		OrderID:   orderID,
		ProductID: request.ProductID,
		Quantity:  uint64(request.Quantity),
		UnitPrice: request.UnitPrice,
		LineTotal: request.UnitPrice * float64(request.Quantity),
	}
}

func RecalculateTotal(order *Order) float32 {
	var total float32
	for _, item := range order.Items {
		total += float32(item.LineTotal)
	}
	order.TotalAmount = total
	return total
}

/*

    public OrderResponse toResponse(Order order) {
        if (order == null) {
            return null;
        }
        List<OrderItemResponse> itemResponses = order.getItems() == null ? List.of() :
                order.getItems().stream()
                        .sorted(Comparator.comparing(OrderItem::getId))
                        .map(this::itemToResponse)
                        .toList();

        Customer customer = order.getCustomer();
        OrderResponse r = new OrderResponse();
        r.setId(order.getId());
        r.setCustomerId(customer != null ? customer.getId() : null);
        r.setCustomerName(customer != null ? customer.getName() : null);
        r.setOrderDate(order.getOrderDate());
        r.setStatus(order.getStatus());
        r.setCurrency(order.getCurrency());
        r.setTotalAmount(order.getTotalAmount() != null
                ? order.getTotalAmount().setScale(4, RoundingMode.HALF_UP)
                : null);
        r.setBillingAddress(order.getBillingAddress());
        r.setShippingAddress(order.getShippingAddress());
        r.setUpdatedAt(order.getUpdatedAt());
        r.setItems(itemResponses);
        r.setInvoiceId(null);
        return r;
    }

    public OrderItemResponse itemToResponse(OrderItem item) {
        if (item == null) {
            return null;
        }
        BigDecimal lineTotal = item.getLineTotal();
        if (lineTotal == null && item.getUnitPrice() != null && item.getQuantity() != null) {
            lineTotal = item.getUnitPrice().multiply(BigDecimal.valueOf(item.getQuantity()))
                    .setScale(4, RoundingMode.HALF_UP);
        } else if (lineTotal != null) {
            lineTotal = lineTotal.setScale(4, RoundingMode.HALF_UP);
        }
        OrderItemResponse r = new OrderItemResponse();
        r.setId(item.getId());
        r.setProductId(item.getProductId());
        r.setQuantity(item.getQuantity());
        r.setUnitPrice(item.getUnitPrice() != null ? item.getUnitPrice().setScale(4, RoundingMode.HALF_UP) : null);
        r.setLineTotal(lineTotal);
        return r;
    }

    public Order newOrderFromRequest(CreateOrderRequest request, Customer customer) {
        String currency = request.getCurrency() != null && !request.getCurrency().isBlank()
                ? request.getCurrency().toUpperCase()
                : "EGP";

        Order order = Order.builder()
                .id(UUID.randomUUID())
                .customer(customer)
                .status(OrderStatusValues.DRAFT)
                .currency(currency)
                .totalAmount(BigDecimal.ZERO.setScale(4, RoundingMode.HALF_UP))
                .billingAddress(request.getBillingAddress().trim())
                .shippingAddress(request.getShippingAddress().trim())
                .items(new java.util.ArrayList<>())
                .build();

        for (OrderLineRequest line : request.getItems()) {
            OrderItem item = lineFromRequest(line, order);
            order.getItems().add(item);
        }
        recalculateTotal(order);
        return order;
    }

    public OrderItem lineFromRequest(OrderLineRequest line, Order order) {
        return OrderItem.builder()
                .id(UUID.randomUUID())
                .order(order)
                .productId(line.getProductId())
                .quantity(line.getQuantity())
                .unitPrice(line.getUnitPrice().setScale(4, RoundingMode.HALF_UP))
                .build();
    }

    public void recalculateTotal(Order order) {
        BigDecimal total = order.getItems().stream()
                .map(i -> i.getUnitPrice().multiply(BigDecimal.valueOf(i.getQuantity())))
                .reduce(BigDecimal.ZERO, BigDecimal::add)
                .setScale(4, RoundingMode.HALF_UP);
        order.setTotalAmount(total);
    }
}

*/
