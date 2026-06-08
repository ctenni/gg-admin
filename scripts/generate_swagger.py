import json
import os
import re
from collections import OrderedDict

API_DIR = os.path.join(os.path.dirname(__file__), '..', 'api', 'admin', 'desc')
OUTPUT_DIR = os.path.join(os.path.dirname(__file__), '..', 'api', 'admin', 'swagger')
OUTPUT_FILE = os.path.join(OUTPUT_DIR, 'swagger.json')

TYPES = {}
ROUTES = []

def parse_api_file(filepath):
    with open(filepath, 'r', encoding='utf-8') as f:
        content = f.read()
    return content

def remove_comments(content):
    content = re.sub(r'//.*', '', content)
    content = re.sub(r'/\*.*?\*/', '', content, flags=re.DOTALL)
    return content

def parse_types(content):
    type_blocks = re.findall(r'type\s*\((.*?)\)', content, re.DOTALL)
    for block in type_blocks:
        block = block.strip()
        type_defs = re.findall(r'(\w+)\s*\{([^}]*)\}', block)
        for name, fields_str in type_defs:
            fields = []
            for line in fields_str.strip().split('\n'):
                line = line.strip()
                if not line:
                    continue
                m = re.match(r'(\w+)\s+(\S+)\s+`json:"([^"]*)"`', line)
                if m:
                    field_name, field_type, json_tag = m.groups()
                    is_array = field_type.startswith('[]')
                    if is_array:
                        item_type = field_type[2:]
                    else:
                        item_type = field_type
                    fields.append({
                        'name': field_name,
                        'type': item_type,
                        'json': json_tag.split(',')[0],
                        'is_array': is_array,
                    })
            TYPES[name] = fields

def parse_routes(content):
    server_blocks = re.finditer(
        r'@server\s*\((.*?)\)\s*service\s+admin-api\s*\{([^}]*)\}',
        content, re.DOTALL
    )
    for sm in server_blocks:
        server_annotations = sm.group(1)
        prefix_m = re.search(r'prefix:\s*(\S+)', server_annotations)
        prefix = prefix_m.group(1) if prefix_m else ''
        group_m = re.search(r'group:\s*(\S+)', server_annotations)
        group = group_m.group(1) if group_m else ''
        jwt = 'JwtAuth' in server_annotations

        service_body = sm.group(2)
        route_pattern = re.compile(
            r'@doc\s+"([^"]*)"\s*@handler\s+(\w+)\s+(\w+)\s+(\S+)\s*\((\w+)\)\s*returns\s*\((\w+)\)'
        )
        for rm in route_pattern.finditer(service_body):
            doc, handler, method, path, req_type, resp_type = rm.groups()
            ROUTES.append({
                'doc': doc,
                'handler': handler,
                'method': method.upper(),
                'path': prefix + path,
                'group': group,
                'jwt': jwt,
                'request': req_type,
                'response': resp_type,
            })

def resolve_type(type_name, visited=None):
    if visited is None:
        visited = set()
    if type_name in visited:
        return {'type': 'object', 'properties': {}, 'description': f'reference to {type_name}'}
    visited = visited | {type_name}

    if type_name in TYPES:
        props = OrderedDict()
        for field in TYPES[type_name]:
            field_type = field['type']
            json_name = field['json']
            is_array = field['is_array']

            if field_type in TYPES:
                if is_array:
                    props[json_name] = {
                        'type': 'array',
                        'items': resolve_type(field_type, visited),
                    }
                else:
                    props[json_name] = resolve_type(field_type, visited)
            elif field_type in ('string', 'int64', 'int', 'uint', 'int32', 'float64', 'float32'):
                type_map = {
                    'string': 'string',
                    'int64': 'integer',
                    'int': 'integer',
                    'uint': 'integer',
                    'int32': 'integer',
                    'float64': 'number',
                    'float32': 'number',
                }
                if is_array:
                    props[json_name] = {
                        'type': 'array',
                        'items': {'type': type_map.get(field_type, 'string')},
                    }
                else:
                    props[json_name] = {'type': type_map.get(field_type, 'string')}
            elif field_type == 'bool':
                if is_array:
                    props[json_name] = {'type': 'array', 'items': {'type': 'boolean'}}
                else:
                    props[json_name] = {'type': 'boolean'}
            else:
                if is_array:
                    props[json_name] = {
                        'type': 'array',
                        'items': {'type': 'string'},
                    }
                else:
                    props[json_name] = {'type': 'string'}
        return {
            'type': 'object',
            'properties': props,
        }
    return {'type': 'string'}

def generate_swagger():
    swagger = OrderedDict()
    swagger['swagger'] = '2.0'
    swagger['info'] = OrderedDict([
        ('title', 'admin 管理端 api'),
        ('description', 'admin 管理端 api'),
        ('version', 'v1'),
    ])
    swagger['host'] = 'localhost:8888'
    swagger['basePath'] = '/'
    swagger['schemes'] = ['http', 'https']

    paths = OrderedDict()
    definitions = OrderedDict()

    for route in ROUTES:
        path = route['path']
        method = route['method'].lower()

        if path not in paths:
            paths[path] = OrderedDict()

        operation = OrderedDict()
        operation['tags'] = [route['group']] if route['group'] else ['default']
        operation['summary'] = route['doc']
        operation['description'] = route['doc']
        operation['operationId'] = route['handler']

        parameters = []
        req_type = route['request']
        if req_type and req_type in TYPES:
            has_body = False
            for field in TYPES[req_type]:
                if field['json']:
                    has_body = True
                    break
            if has_body:
                def_name = req_type
                if def_name not in definitions:
                    definitions[def_name] = resolve_type(def_name)
                parameters.append({
                    'in': 'body',
                    'name': 'body',
                    'description': '',
                    'required': True,
                    'schema': {'$ref': f'#/definitions/{def_name}'},
                })
        operation['parameters'] = parameters

        responses = OrderedDict()
        resp_type = route['response']
        if resp_type and resp_type in TYPES:
            def_name = resp_type
            if def_name not in definitions:
                definitions[def_name] = resolve_type(def_name)
            responses['200'] = OrderedDict([
                ('description', '成功'),
                ('schema', {'$ref': f'#/definitions/{def_name}'}),
            ])
        else:
            responses['200'] = OrderedDict([
                ('description', '成功'),
            ])
        operation['responses'] = responses

        if route['jwt']:
            operation['security'] = [{'Bearer': []}]

        paths[path][method] = operation

    swagger['paths'] = paths
    swagger['definitions'] = definitions

    swagger['securityDefinitions'] = OrderedDict([
        ('Bearer', OrderedDict([
            ('type', 'apiKey'),
            ('name', 'Authorization'),
            ('in', 'header'),
        ])),
    ])

    return swagger

def main():
    all_api_files = []
    for root, dirs, files in os.walk(API_DIR):
        for f in files:
            if f.endswith('.api'):
                all_api_files.append(os.path.join(root, f))

    combined_content = ''
    for fpath in all_api_files:
        content = parse_api_file(fpath)
        combined_content += content + '\n'

    cleaned = remove_comments(combined_content)
    parse_types(cleaned)
    parse_routes(cleaned)

    os.makedirs(OUTPUT_DIR, exist_ok=True)

    swagger = generate_swagger()
    with open(OUTPUT_FILE, 'w', encoding='utf-8') as f:
        json.dump(swagger, f, ensure_ascii=False, indent=2)

    print(f'Swagger JSON generated: {OUTPUT_FILE}')
    print(f'Types: {len(TYPES)}, Routes: {len(ROUTES)}')

if __name__ == '__main__':
    main()
