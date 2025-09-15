async function getOrder() {
  let inputElement = document.getElementById("order-uid");
  let uid = inputElement.value.trim();

  if (!uid) {
    return;
  }

  try {
    const response = await fetch(`http://localhost:8080/order/${uid}`);

    if (!response.ok) {
      throw new Error(`Ошибка HTTP: ${response.status}`);
    }

    let data = await response.json();
    displayData(data);
    console.log("Ответ от сервера:", data);
  } catch (error) {
    console.error("Ошибка:", error);
  }
}

function displayData(data) {
  let container = document.getElementById("container");

  let oldOrder = document.getElementById("order");
  if (oldOrder != null) {
    oldOrder.remove();
  }

  let newOrder = document.createElement("div");
  newOrder.className = "container";
  newOrder.id = "order";

  container.appendChild(newOrder);

  createOrder(data);
  createDelivery(data.delivery);
  createPayment(data.payment);
  createOrderItems(data.items);
}

function createOrder(order) {
  let container = document.getElementById("order");

  let block = document.createElement("div");
  block.className = "info-block block";

  let header = document.createElement("p");
  header.className = "header-text";
  header.textContent = "Основная информация";

  let main = document.createElement("div");
  main.className = "info-block-main";

  let leftColumn = createColumn();
  leftColumn.appendChild(createColumnItem("Order uid", order.order_uid));
  leftColumn.appendChild(createColumnItem("Track number", order.track_number));
  leftColumn.appendChild(createColumnItem("Entry", order.entry));
  leftColumn.appendChild(createColumnItem("Locale", order.locale));
  leftColumn.appendChild(
    createColumnItem("Internal signature", order.internal_signature)
  );
  leftColumn.appendChild(createColumnItem("Customer id", order.customer_id));

  let rightColumn = createColumn();
  rightColumn.appendChild(
    createColumnItem("Delivery service", order.delivery_service)
  );
  rightColumn.appendChild(createColumnItem("Shardkey", order.shardkey));
  rightColumn.appendChild(createColumnItem("Sm id", order.sm_id));
  rightColumn.appendChild(createColumnItem("Date created", order.date_created));
  rightColumn.appendChild(createColumnItem("Oof shard", order.oof_shard));

  main.appendChild(leftColumn);
  main.appendChild(rightColumn);

  block.appendChild(header);
  block.appendChild(main);

  container.appendChild(block);
}

function createDelivery(delivery) {
  let container = document.getElementById("order");

  let block = document.createElement("div");
  block.className = "info-block block";

  let header = document.createElement("p");
  header.className = "header-text";
  header.textContent = "Доставка";

  let main = document.createElement("div");
  main.className = "info-block-main";

  let leftColumn = createColumn();
  leftColumn.appendChild(createColumnItem("Name", delivery.name));
  leftColumn.appendChild(createColumnItem("Phone", delivery.phone));
  leftColumn.appendChild(createColumnItem("Zip", delivery.zip));
  leftColumn.appendChild(createColumnItem("City", delivery.city));

  let rightColumn = createColumn();
  rightColumn.appendChild(createColumnItem("Address", delivery.address));
  rightColumn.appendChild(createColumnItem("Region", delivery.region));
  rightColumn.appendChild(createColumnItem("Email", delivery.email));

  main.appendChild(leftColumn);
  main.appendChild(rightColumn);

  block.appendChild(header);
  block.appendChild(main);

  container.appendChild(block);
}

function createPayment(payment) {
  let container = document.getElementById("order");

  let block = document.createElement("div");
  block.className = "info-block block";

  let header = document.createElement("p");
  header.className = "header-text";
  header.textContent = "Оплата";

  let main = document.createElement("div");
  main.className = "info-block-main";

  let leftColumn = createColumn();
  leftColumn.appendChild(createColumnItem("Transaction", payment.transaction));
  leftColumn.appendChild(createColumnItem("Request id", payment.request_id));
  leftColumn.appendChild(createColumnItem("Currency", payment.currency));
  leftColumn.appendChild(createColumnItem("Provider", payment.provider));
  leftColumn.appendChild(createColumnItem("Amount", payment.amount));

  let rightColumn = createColumn();
  rightColumn.appendChild(createColumnItem("Payment dt", payment.payment_dt));
  rightColumn.appendChild(createColumnItem("Bank", payment.bank));
  rightColumn.appendChild(
    createColumnItem("Delivery cost", payment.delivery_cost)
  );
  rightColumn.appendChild(createColumnItem("Goods total", payment.goods_total));
  rightColumn.appendChild(createColumnItem("Custom fee", payment.custom_fee));

  main.appendChild(leftColumn);
  main.appendChild(rightColumn);

  block.appendChild(header);
  block.appendChild(main);

  container.appendChild(block);
}

function createOrderItems(orderItems) {
  let container = document.getElementById("order");

  let header = document.createElement("p");
  header.className = "order_items-block header-text";
  header.textContent = "Товары";

  container.appendChild(header);

  for (let i = 0; i < orderItems.length; i++) {
    createOrderItem(i, orderItems[i]);
  }
}

function createOrderItem(id, orderItem) {
  let container = document.getElementById("order");

  let block = document.createElement("div");
  block.className = "info-block block";

  let header = document.createElement("p");
  header.className = "header-text";
  header.textContent = `${id + 1}`;

  let main = document.createElement("div");
  main.className = "info-block-main";

  let leftColumn = createColumn();
  leftColumn.appendChild(createColumnItem("Chrt id", orderItem.chrt_id));
  leftColumn.appendChild(
    createColumnItem("Track number", orderItem.track_number)
  );
  leftColumn.appendChild(createColumnItem("Price", orderItem.price));
  leftColumn.appendChild(createColumnItem("Rid", orderItem.rid));
  leftColumn.appendChild(createColumnItem("Name", orderItem.name));
  leftColumn.appendChild(createColumnItem("Sale", orderItem.sale));

  let rightColumn = createColumn();
  rightColumn.appendChild(createColumnItem("Size", orderItem.size));
  rightColumn.appendChild(
    createColumnItem("Total price", orderItem.total_price)
  );
  rightColumn.appendChild(createColumnItem("Nm id", orderItem.nm_id));
  rightColumn.appendChild(createColumnItem("Brand", orderItem.brand));
  rightColumn.appendChild(createColumnItem("Status", orderItem.status));

  main.appendChild(leftColumn);
  main.appendChild(rightColumn);

  block.appendChild(header);
  block.appendChild(main);

  container.appendChild(block);
}

function createColumn() {
  let column = document.createElement("div");
  column.className = "info-block-main-column";

  return column;
}

function createColumnItem(key, value) {
  let columnItem = document.createElement("div");
  columnItem.className = "info-block-main-column-item";

  let keyColumnItem = document.createElement("p");
  keyColumnItem.className = "secondary-text";
  keyColumnItem.textContent = key;

  let valueColumnItem = document.createElement("p");
  valueColumnItem.className = "primary-text";
  valueColumnItem.textContent = value;

  columnItem.appendChild(keyColumnItem);
  columnItem.appendChild(valueColumnItem);

  return columnItem;
}
