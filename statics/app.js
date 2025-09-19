document.addEventListener("DOMContentLoaded", () => {
  // Elements
  const nodeInput = document.getElementById("node-input");
  const addNodeButton = document.getElementById("add-node-button");
  const nodesList = document.getElementById("nodes-list");

  const edgeFromSelect = document.getElementById("edge-from");
  const edgeToSelect = document.getElementById("edge-to");
  const edgeDistanceInput = document.getElementById("edge-distance");
  const addEdgeButton = document.getElementById("add-edge-button");
  const edgesList = document.getElementById("edges-list");

  const startNodeSelect = document.getElementById("start-node");
  const endNodeSelect = document.getElementById("end-node");
  const solveButton = document.getElementById("solve-button");
  const resultText = document.getElementById("result-text");
  const networkContainer = document.getElementById("mynetwork");

  // Data storage
  let nodesData = [];
  let edgesData = [];
  let network = null;

  // Vis.js network data
  const nodes = new vis.DataSet([]);
  const edges = new vis.DataSet([]);

  const data = {
    nodes: nodes,
    edges: edges,
  };

  const options = {
    edges: {
      arrows: {
        to: { enabled: false },
      },
      font: {
        align: "top",
      },
    },
    physics: {
      stabilization: false,
      enabled: true,
      solver: "forceAtlas2Based",
      forceAtlas2Based: {
        gravitationalConstant: -26,
        centralGravity: 0.005,
        springLength: 230,
        springConstant: 0.18,
      },
    },
    nodes: {
      shape: "circle",
      size: 25,
      font: {
        size: 16,
        color: "#333333",
      },
      borderWidth: 2,
      color: {
        border: "#2B7CE9",
        background: "#97C2FC",
      },
    },
  };

  // Initialize network
  function createNetwork() {
    if (network !== null) {
      network.destroy();
    }
    network = new vis.Network(networkContainer, data, options);
  }

  // Update select options
  function updateSelects() {
    // Clear all selects
    edgeFromSelect.innerHTML = '<option value="">Select node</option>';
    edgeToSelect.innerHTML = '<option value="">Select node</option>';
    startNodeSelect.innerHTML = '<option value="">Start node</option>';
    endNodeSelect.innerHTML = '<option value="">End node</option>';

    // Add nodes to selects
    nodesData.forEach((node) => {
      const option1 = new Option(node, node);
      const option2 = new Option(node, node);
      const option3 = new Option(node, node);
      const option4 = new Option(node, node);

      edgeFromSelect.add(option1);
      edgeToSelect.add(option2);
      startNodeSelect.add(option3);
      endNodeSelect.add(option4);
    });
  }

  // Update nodes list display
  function updateNodesDisplay() {
    nodesList.innerHTML = "";
    nodesData.forEach((node) => {
      const tag = document.createElement("span");
      tag.className =
        "inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-info text-white";
      tag.innerHTML = `
        ${node} 
        <button class="ml-2 text-white hover:text-red-200 transition-colors" onclick="removeNode('${node}')">
          <i class="fas fa-times text-xs"></i>
        </button>
      `;
      nodesList.appendChild(tag);
    });
  }

  // Update edges list display
  function updateEdgesDisplay() {
    edgesList.innerHTML = "";
    edgesData.forEach((edge, index) => {
      const li = document.createElement("li");
      li.className =
        "flex items-center justify-between p-3 bg-white rounded-lg border border-gray-200";
      li.innerHTML = `
        <span class="text-gray-700">
          <strong class="text-gray-900">${edge.from}</strong> → <strong class="text-gray-900">${edge.to}</strong> 
          <span class="text-sm text-gray-500">(${edge.distance})</span>
        </span>
        <button class="px-3 py-1 bg-danger text-white rounded hover:bg-red-600 transition-colors text-sm" onclick="removeEdge(${index})">
          <i class="fas fa-trash text-xs"></i>
        </button>
      `;
      edgesList.appendChild(li);
    });
  }

  // Update network visualization
  function updateNetwork() {
    // Update nodes in vis.js
    const visNodes = nodesData.map((node) => ({
      id: node,
      label: node,
    }));
    nodes.clear();
    nodes.add(visNodes);

    // Update edges in vis.js
    const visEdges = edgesData.map((edge, index) => ({
      id: index,
      from: edge.from,
      to: edge.to,
      label: edge.distance.toString(),
    }));
    edges.clear();
    edges.add(visEdges);

    createNetwork();
  }

  // Add node
  addNodeButton.addEventListener("click", () => {
    const nodeName = nodeInput.value.trim();
    if (nodeName && !nodesData.includes(nodeName)) {
      nodesData.push(nodeName);
      nodeInput.value = "";
      updateNodesDisplay();
      updateSelects();
      updateNetwork();
    }
  });

  // Add node on Enter key
  nodeInput.addEventListener("keypress", (e) => {
    if (e.key === "Enter") {
      addNodeButton.click();
    }
  });

  // Add edge
  addEdgeButton.addEventListener("click", () => {
    const from = edgeFromSelect.value;
    const to = edgeToSelect.value;
    const distance = parseFloat(edgeDistanceInput.value);

    if (from && to && !isNaN(distance) && distance > 0 && from !== to) {
      // Check if edge already exists
      const exists = edgesData.some(
        (edge) =>
          (edge.from === from && edge.to === to) ||
          (edge.from === to && edge.to === from)
      );

      if (!exists) {
        edgesData.push({ from, to, distance });
        edgeFromSelect.value = "";
        edgeToSelect.value = "";
        edgeDistanceInput.value = "";
        updateEdgesDisplay();
        updateNetwork();
      } else {
        showNotification(
          "A connection already exists between these nodes",
          "warning"
        );
      }
    } else {
      showNotification("Please fill in all fields correctly", "error");
    }
  });

  // Remove node
  window.removeNode = (nodeName) => {
    nodesData = nodesData.filter((node) => node !== nodeName);
    edgesData = edgesData.filter(
      (edge) => edge.from !== nodeName && edge.to !== nodeName
    );
    updateNodesDisplay();
    updateEdgesDisplay();
    updateSelects();
    updateNetwork();
  };

  // Remove edge
  window.removeEdge = (index) => {
    edgesData.splice(index, 1);
    updateEdgesDisplay();
    updateNetwork();
  };

  // Solve shortest path
  solveButton.addEventListener("click", () => {
    const start = startNodeSelect.value;
    const end = endNodeSelect.value;

    if (!start || !end) {
      showNotification("Please select start and end nodes", "error");
      return;
    }

    if (nodesData.length === 0 || edgesData.length === 0) {
      showNotification(
        "Please add nodes and connections before searching for a route",
        "error"
      );
      return;
    }

    const requestData = {
      start: start,
      end: end,
      nodes: nodesData,
      edges: edgesData,
    };

    fetch("/solve", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(requestData),
    })
      .then((response) => response.json())
      .then((data) => {
        if (data.path && data.path.length > 0) {
          resultText.textContent = `Shortest path: ${data.path.join(
            " → "
          )}. Total distance: ${data.distance}`;
          highlightPath(data.path);
          showNotification(`Path found! Distance: ${data.distance}`, "success");
        } else {
          resultText.textContent = "No path found between the selected nodes.";
          updateNetwork();
          showNotification(
            "No path could be found between these nodes",
            "warning"
          );
        }
      })
      .catch((error) => {
        console.error("Error:", error);
        resultText.textContent =
          "An error occurred while searching for the route. Please check the console.";
        showNotification(
          "An error occurred while processing your request",
          "error"
        );
      });
  });

  function highlightPath(path) {
    updateNetwork(); // Reset the graph

    const pathEdges = [];
    for (let i = 0; i < path.length - 1; i++) {
      const from = path[i];
      const to = path[i + 1];

      const edgeIndex = edgesData.findIndex(
        (e) =>
          (e.from === from && e.to === to) || (e.from === to && e.to === from)
      );

      if (edgeIndex !== -1) {
        pathEdges.push(edgeIndex);
      }
    }

    // Update edges with highlighting
    const visEdges = edgesData.map((edge, index) => ({
      id: index,
      from: edge.from,
      to: edge.to,
      label: edge.distance.toString(),
      color: pathEdges.includes(index) ? { color: "red" } : undefined,
      width: pathEdges.includes(index) ? 3 : 1,
    }));

    edges.clear();
    edges.add(visEdges);
  }

  // Show notification function
  function showNotification(message, type = "info") {
    // Remove existing notifications
    const existingNotifications = document.querySelectorAll(
      ".notification-toast"
    );
    existingNotifications.forEach((notification) => notification.remove());

    const notification = document.createElement("div");
    notification.className = `notification-toast fixed top-4 right-4 px-6 py-4 rounded-lg shadow-lg z-50 max-w-sm transition-all duration-300 transform translate-x-full`;

    const colors = {
      info: "bg-blue-500 text-white",
      success: "bg-green-500 text-white",
      warning: "bg-yellow-500 text-white",
      error: "bg-red-500 text-white",
    };

    const icons = {
      info: "fas fa-info-circle",
      success: "fas fa-check-circle",
      warning: "fas fa-exclamation-triangle",
      error: "fas fa-times-circle",
    };

    notification.className += ` ${colors[type]}`;
    notification.innerHTML = `
      <div class="flex items-center">
        <i class="${icons[type]} mr-3"></i>
        <span>${message}</span>
        <button class="ml-4 text-white hover:text-gray-200" onclick="this.parentElement.parentElement.remove()">
          <i class="fas fa-times"></i>
        </button>
      </div>
    `;

    document.body.appendChild(notification);

    // Animate in
    setTimeout(() => {
      notification.style.transform = "translateX(0)";
    }, 100);

    // Auto remove after 4 seconds
    setTimeout(() => {
      notification.style.transform = "translateX(100%)";
      setTimeout(() => notification.remove(), 300);
    }, 4000);
  }

  // Initialize
  createNetwork();
});
