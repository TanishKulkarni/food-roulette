import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../services/api_service.dart';

class GroupDetailScreen extends StatefulWidget {
  final Map<String, dynamic> group;
  const GroupDetailScreen({super.key, required this.group});
  @override
  State<GroupDetailScreen> createState() => _GroupDetailScreenState();
}

class _GroupDetailScreenState extends State<GroupDetailScreen> {
  late Future<List<dynamic>> members;

  @override
  void initState() {
    super.initState();
    members = ApiService.instance.getMembers(widget.group['id']);
  }

  @override
  Widget build(BuildContext context) {
    final code = widget.group['invite_code'] ?? '';
    return Scaffold(
      appBar: AppBar(title: Text(widget.group['name'] ?? 'Group')),
      body: Column(
        children: [
          Card(
            margin: const EdgeInsets.all(16),
            child: ListTile(
              title: const Text('Invite code'),
              subtitle: Text(
                code,
                style: const TextStyle(fontSize: 24, letterSpacing: 4),
              ),
              trailing: IconButton(
                icon: const Icon(Icons.copy),
                onPressed: () {
                  Clipboard.setData(ClipboardData(text: code));
                  ScaffoldMessenger.of(
                    context,
                  ).showSnackBar(const SnackBar(content: Text('Code copied')));
                },
              ),
            ),
          ),
          const Padding(
            padding: EdgeInsets.symmetric(horizontal: 16),
            child: Align(
              alignment: Alignment.centerLeft,
              child: Text(
                'Members',
                style: TextStyle(fontWeight: FontWeight.bold),
              ),
            ),
          ),
          Expanded(
            child: FutureBuilder<List<dynamic>>(
              future: members,
              builder: (_, snap) {
                if (snap.connectionState != ConnectionState.done) {
                  return const Center(child: CircularProgressIndicator());
                }
                if (snap.hasError)
                  return Center(child: Text(snap.error.toString()));
                final list = snap.data!;
                return ListView.builder(
                  itemCount: list.length,
                  itemBuilder: (_, i) => ListTile(
                    leading: const Icon(Icons.person),
                    title: Text(list[i]['name'] ?? list[i]['email'] ?? 'User'),
                    trailing: Text(list[i]['role'] ?? ''),
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}
