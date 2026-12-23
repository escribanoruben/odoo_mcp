## Purpose

Garantizar que las herramientas MCP de escritura solo se ejecuten tras una confirmación explícita e inequívoca del usuario y que los parámetros de entrada de `update_task` y el resto de herramientas sean válidos antes de contactar con Odoo.

## ADDED Requirements

### Requirement: Confirmación explícita de escrituras
Una operación de escritura SHALL ejecutarse únicamente cuando la respuesta de elicitación tenga `Action: "accept"` y `Content["confirm"]` sea exactamente el booleano `true`. Cualquier otra acción o un campo `confirm` ausente, falso o de tipo distinto MUST abortar la escritura sin llamar a Odoo.

#### Scenario: Aceptación con confirmación verdadera
- **WHEN** el cliente reenvía la llamada con una respuesta de confirmación `Action: "accept"` y `confirm: true`
- **THEN** el handler SHALL ejecutar la operación de escritura en Odoo

#### Scenario: Aceptación sin campo confirm
- **WHEN** el cliente envía `Action: "accept"` con `Content` vacío o sin la clave `confirm`
- **THEN** el handler MUST devolver error y MUST NOT ejecutar la escritura

#### Scenario: Confirmación con tipo incorrecto
- **WHEN** el cliente envía `Action: "accept"` con `confirm: "true"` o `confirm: false`
- **THEN** el handler MUST devolver error y MUST NOT ejecutar la escritura

#### Scenario: Rechazo o cancelación
- **WHEN** el cliente envía `Action: "decline"` o `Action: "cancel"`
- **THEN** el handler MUST devolver error y MUST NOT ejecutar la escritura

### Requirement: Política de confirmación del servidor
El servidor SHALL mantener `confirm_writes = "required"` por defecto, abortando cuando el cliente no soporta elicitation. Con `confirm_writes = "optional"` o `AllowUnconfirmed`, cuándo el cliente no soporta elicitation SHALL permitir ejecutar sin confirmar, pero si el cliente la soporta MUST seguir pidiendo confirmación.

#### Scenario: Cliente sin elicitation en modo required
- **WHEN** el cliente no declara capability de elicitation y `confirm_writes` es `required`
- **THEN** la escritura MUST abortarse con error

#### Scenario: Cliente sin elicitation en modo optional
- **WHEN** el cliente no declara capability de elicitation y `confirm_writes` es `optional`
- **THEN** la escritura SHALL ejecutarse sin confirmación

### Requirement: Limpieza explícita de campos en update_task
`update_task` SHALL permitir vaciar `description` y `date_deadline` mediante flags explícitos de aplicación (`set_description` y `set_date_deadline` o mecanismo equivalente documentado), distinguiendo omitir el campo de enviarlo vacío. Los campos numéricos opcionales SHALL seguir usando flags de aplicación para distinguir 0 de omitido.

#### Scenario: Vaciar descripción
- **WHEN** el cliente llama `update_task` con `set_description: true` y `description: ""`
- **THEN** la actualización SHALL enviar el campo `description` vacío a Odoo

#### Scenario: Vaciar fecha límite
- **WHEN** el cliente llama `update_task` con `set_date_deadline: true` y `date_deadline: ""` (o `false`)
- **THEN** la actualización SHALL limpiar `date_deadline` en Odoo

#### Scenario: Descripción omitida no se modifica
- **WHEN** el cliente llama `update_task` sin `set_description`
- **THEN** el campo `description` MUST NOT enviarse a Odoo aunque llegue vacío

### Requirement: Validación previa de update_task
`update_task` SHALL validar que existe al menos un campo efectivamente aplicable antes de solicitar confirmación. Si no hay cambios, MUST devolver error sin iniciar el flujo de elicitation ni llamar a Odoo.

#### Scenario: Actualización sin campos
- **WHEN** el cliente llama `update_task` solo con `task_id`
- **THEN** el handler MUST devolver error de validación sin pedir confirmación

### Requirement: Validación de enteros en inputs MCP
Los handlers SHALL rechazar IDs no positivos o no enteros (`task_id`, `project_id`, `assigned_user_id`, `tag_ids`) y límites fuera de rango antes de llamar a Odoo. Los valores `float64` con parte decimal MUST considerarse inválidos en vez de truncarse silenciosamente.

#### Scenario: task_id decimal
- **WHEN** el cliente envía `task_id: 5.9`
- **THEN** el handler MUST devolver error de validación y MUST NOT consultar Odoo

#### Scenario: Límite negativo
- **WHEN** el cliente envía `limit: -1` en `list_tasks`
- **THEN** el handler SHALL aplicar el comportamiento documentado (valor por defecto o error) de forma explícita y testeada
