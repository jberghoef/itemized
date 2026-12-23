---
title: MCP server
summary: Connect AI assistants (Claude, Vibe, etc.) to your itemized inventory using the Model Context Protocol.
audience: user
entry_point: configure
order: 8
capabilities:
  - mcp-server
  - user-auth
screens: []
---

![Settings page showing the API Tokens panel where Personal API Tokens are created](../assets/settings.png)

itemized includes a built-in **MCP (Model Context Protocol) server** that lets AI assistants—such as **Claude Desktop**, **Vibe**, and other MCP-compatible clients—interact with your inventory using natural language. Ask "what's expiring soon?", "add milk to my shopping list", or "how many eggs do I have?" without writing custom scripts.

## How it works

The MCP server runs inside the itemized binary and is mounted at `/mcp` using **streamable HTTP** transport. It uses the same **Personal API Tokens** (`itm_...`) you already create for Home Assistant and other integrations—no new credentials to manage.

```
AI assistant  ←→  MCP (streamable HTTP)  ←→  itemized /mcp  ←→  SQLite
```

## Setup

### 1. Create a Personal API Token

1. Open **Settings → API Tokens**.
2. Enter a descriptive name (for example, `Claude Desktop`).
3. Select **Create Token** and copy the `itm_...` value immediately.

### 2. Configure your AI assistant

#### Claude Desktop

Add itemized to your Claude Desktop configuration file
(`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "itemized": {
      "url": "https://itemized.example.com/mcp",
      "headers": {
        "Authorization": "Bearer itm_your_token_here"
      }
    }
  }
}
```

If itemized is served under a subpath (e.g. `BASE_PATH=/itemized`), use
`https://itemized.example.com/itemized/mcp` as the URL.

#### Vibe

Add itemized as an MCP server in your Vibe configuration:

```json
{
  "mcpServers": {
    "itemized": {
      "url": "https://itemized.example.com/mcp",
      "headers": {
        "Authorization": "Bearer itm_your_token_here"
      }
    }
  }
}
```

### 3. Start a conversation

Once connected, you can talk to your inventory naturally:

- **"What's in my inventory?"** — lists in-stock products
- **"What's expiring soon?"** — shows items due soon or overdue
- **"Add milk to my shopping list"** — pins milk to the shopping list
- **"I used the last yogurt"** — marks the yogurt item as consumed
- **"How many eggs do I have?"** — counts in-stock egg items
- **"What's on my shopping list?"** — lists shopping list items

## Available tools

### Inventory (read-only)

| Tool | Description |
|------|-------------|
| `list_products` | List products with filters (status, category, location, search query) |
| `get_product` | Get detailed info about a single product including variants and items |
| `list_categories` | List all product categories with hierarchy |
| `list_locations` | List all storage locations with hierarchy |
| `search_products` | Search products by name, barcode, or keywords |

### Categories (read/write)

| Tool | Description |
|------|-------------|
| `create_category` | Create a category, optionally under a parent category |
| `get_category` | Get a category with its effective custom field definitions (including inherited ones) |
| `update_category` | Update a category's name or parent |
| `delete_category` | Delete a category; subcategories become top-level and its custom fields and their values are deleted |

### Locations (read/write)

| Tool | Description |
|------|-------------|
| `create_location` | Create a location, optionally under a parent, with a freezer flag |
| `get_location` | Get a location together with the items stored there |
| `update_location` | Update a location's name, parent, or freezer flag |
| `delete_location` | Delete a location; items stored there are left without a location and sublocations become top-level |

### Products (read/write)

| Tool | Description |
|------|-------------|
| `create_product` | Create a product with category, default location, due-date and measurement settings |
| `update_product` | Update a product |
| `delete_product` | Delete a product; also deletes its variants, barcodes and all items including history |

### Variants and barcodes (read/write)

| Tool | Description |
|------|-------------|
| `create_variant` | Create a variant under a product, with measurements, barcodes, and custom fields |
| `update_variant` | Update a variant's name, measurements, or custom fields |
| `delete_variant` | Delete a variant; its barcodes are deleted and items keep no variant |
| `create_barcode` | Add a barcode to a variant |
| `delete_barcode` | Delete a barcode |

### Stock (read/write)

| Tool | Description |
|------|-------------|
| `list_items` | List individual stock items with filters (status, product, location, due dates) |
| `create_items` | Create stock items for a product (quantity, location, dates, measurements, custom fields) |
| `update_item` | Update an item (location, dates, notes, measurements, custom fields, ...) |
| `delete_item` | Delete a stock item |
| `open_item` | Mark an item as opened and recalculate its due date |
| `transfer_item` | Move an item to another location |
| `consume_item` | Mark an item as consumed (used or spoiled) |
| `consume_next_item` | Consume the next-due unconsumed item for a product |
| `consume_all_items` | Consume all unconsumed items for a product |
| `purchase_item` | Record a purchase: create new in-stock items for a product |

### Shopping list (read/write)

| Tool | Description |
|------|-------------|
| `list_shopping_list` | List items on the shopping list |
| `add_to_shopping_list` | Add a product to the shopping list |
| `remove_from_shopping_list` | Remove a product from the shopping list |

### Summary (read-only)

| Tool | Description |
|------|-------------|
| `get_summary` | Get inventory summary with counts (in-stock, due soon, overdue, low stock, shopping list) |

All `update_*` tools change only the fields you provide; an explicit `null`
clears a nullable field (for measurements, clear the value and unit together).

## Demo mode

When itemized runs in **demo mode** (`DEMO_MODE=true`), read-only tools work
normally (auto-authenticated as the demo user): `list_products`, `get_product`,
`list_categories`, `list_locations`, `search_products`, `list_items`,
`list_shopping_list`, `get_summary`, `get_category`, and `get_location`.
All mutating tools return an error indicating the operation is disabled in
demo mode. This is deliberately stricter than the REST API, which still allows
catalog writes in demo mode.

## Role-based access

MCP tools enforce the same **admin**/**member** role checks as the REST API.
Tokens inherit the owning user's role. In v1, all available tools are
accessible to both admin and member roles.

## Security

- The MCP endpoint requires authentication via `Authorization: Bearer itm_...`
  or a valid session cookie—unauthenticated requests receive HTTP 401.
- Personal API Tokens are stored as SHA-256 hashes; the plaintext token is
  shown only once at creation.
- Sensitive custom fields are never exposed through MCP tools.
- The MCP server does not create new user accounts—users must already exist.

See the [HTTP API reference](../api.md) for the REST API endpoints.
