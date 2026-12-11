document.addEventListener("DOMContentLoaded", () => {
  const lines = document.querySelector("[data-line-items]");
  const template = document.querySelector("#order-item-template");
  const addButton = document.querySelector("[data-add-line]");

  if (lines && template && addButton) {
    addButton.addEventListener("click", () => {
      if (lines.children.length >= 20) return;
      lines.append(template.content.cloneNode(true));
    });
    lines.addEventListener("click", (event) => {
      if (event.target.matches("[data-remove-line]") && lines.children.length > 1) {
        event.target.closest(".line-item").remove();
      }
    });
  }

  const customerSelect = document.querySelector("[data-customer-select]");
  const newCustomer = document.querySelector("[data-new-customer]");
  if (customerSelect && newCustomer) {
    const updateCustomer = () => { newCustomer.hidden = customerSelect.value !== "0"; };
    customerSelect.addEventListener("change", updateCustomer);
    updateCustomer();
  }

  const deliverySelect = document.querySelector("[data-delivery-select]");
  const deliveryAddress = document.querySelector("[data-delivery-address]");
  if (deliverySelect && deliveryAddress) {
    const addressField = deliveryAddress.querySelector("textarea");
    const updateDelivery = () => {
      const needsAddress = deliverySelect.value === "Antar";
      deliveryAddress.hidden = !needsAddress;
      addressField.required = needsAddress;
    };
    deliverySelect.addEventListener("change", updateDelivery);
    updateDelivery();
  }

  const expenseCategory = document.querySelector("[data-expense-category]");
  const expenseMachine = document.querySelector("[data-expense-machine]");
  if (expenseCategory && expenseMachine) {
    const machineSelect = expenseMachine.querySelector("select");
    const updateMachine = () => {
      const needsMachine = expenseCategory.options[expenseCategory.selectedIndex].text === "Servis Mesin";
      expenseMachine.hidden = !needsMachine;
      machineSelect.required = needsMachine;
      if (!needsMachine) machineSelect.value = "";
    };
    expenseCategory.addEventListener("change", updateMachine);
    updateMachine();
  }

  const reportPeriod = document.querySelector("[data-report-period]");
  if (reportPeriod) {
    const customDates = document.querySelectorAll("[data-custom-date]");
    const updatePeriod = () => {
      const isCustom = reportPeriod.value === "custom";
      customDates.forEach((field) => {
        const input = field.querySelector("input");
        field.hidden = !isCustom;
        input.required = isCustom;
      });
    };
    reportPeriod.addEventListener("change", updatePeriod);
    updatePeriod();
  }

  document.querySelectorAll("form[data-submit-feedback]").forEach((form) => {
    form.addEventListener("submit", () => {
      form.setAttribute("aria-busy", "true");
      const button = form.querySelector('button[type="submit"]');
      if (button) {
        button.disabled = true;
        button.textContent = "Memproses...";
      }
    });
  });

  document.querySelectorAll(".print-button").forEach((button) => {
    button.addEventListener("click", () => window.print());
  });
});
