package portal

// 更新dashboardHTML，使用转义函数
const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Redis Pub/Sub Monitor</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: Arial, sans-serif; background: #f5f5f5; color: #333; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { background: #2c3e50; color: white; padding: 20px; border-radius: 5px; margin-bottom: 20px; }
        .stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin-bottom: 20px; }
        .stat-card { background: white; padding: 20px; border-radius: 5px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .stat-value { font-size: 24px; font-weight: bold; color: #2c3e50; }
        .stat-label { color: #7f8c8d; font-size: 14px; }
        .section { background: white; padding: 20px; border-radius: 5px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); margin-bottom: 20px; }
        .section h2 { margin-bottom: 15px; color: #2c3e50; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background: #f8f9fa; font-weight: 600; }
        .status-online { color: #27ae60; }
        .status-offline { color: #e74c3c; }
        .charts { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 20px; }
        .chart-container { background: white; padding: 20px; border-radius: 5px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Redis Pub/Sub Monitor</h1>
            <p>Real-time monitoring of message channels and consumers</p>
        </div>

        <div class="stats-grid" id="system-stats">
            <!-- System stats will be populated by JavaScript -->
        </div>

        <div class="charts">
            <div class="chart-container">
                <canvas id="messageChart"></canvas>
            </div>
            <div class="chart-container">
                <canvas id="throughputChart"></canvas>
            </div>
        </div>

        <div class="section">
            <h2>Channels</h2>
            <div id="channels-table">
                <table>
                    <thead>
                        <tr>
                            <th>Channel</th>
                            <th>Published</th>
                            <th>Consumed</th>
                            <th>Pending</th>
                            <th>Failed</th>
                            <th>Subscribers</th>
                            <th>Last Activity</th>
                        </tr>
                    </thead>
                    <tbody id="channels-body">
                        <!-- Channels data will be populated by JavaScript -->
                    </tbody>
                </table>
            </div>
        </div>

        <div class="section">
            <h2>Consumers</h2>
            <div id="consumers-table">
                <table>
                    <thead>
                        <tr>
                            <th>ID</th>
                            <th>Channel</th>
                            <th>Status</th>
                            <th>Messages</th>
                            <th>Rate</th>
                            <th>Last Active</th>
                            <th>Uptime</th>
                        </tr>
                    </thead>
                    <tbody id="consumers-body">
                        <!-- Consumers data will be populated by JavaScript -->
                    </tbody>
                </table>
            </div>
        </div>
    </div>

    <script>
        let messageChart, throughputChart;
        let messageData = { published: [], consumed: [], labels: [] };
        
        // Initialize charts
        function initCharts() {
            const messageCtx = document.getElementById('messageChart').getContext('2d');
            messageChart = new Chart(messageCtx, {
                type: 'line',
                data: {
                    labels: messageData.labels,
                    datasets: [
                        {
                            label: 'Messages Published',
                            data: messageData.published,
                            borderColor: 'rgb(75, 192, 192)',
                            tension: 0.1
                        },
                        {
                            label: 'Messages Consumed',
                            data: messageData.consumed,
                            borderColor: 'rgb(255, 99, 132)',
                            tension: 0.1
                        }
                    ]
                },
                options: {
                    responsive: true,
                    plugins: {
                        title: {
                            display: true,
                            text: 'Message Flow'
                        }
                    }
                }
            });

            const throughputCtx = document.getElementById('throughputChart').getContext('2d');
            throughputChart = new Chart(throughputCtx, {
                type: 'bar',
                data: {
                    labels: [],
                    datasets: [
                        {
                            label: 'Publish Rate',
                            data: [],
                            backgroundColor: 'rgba(75, 192, 192, 0.6)'
                        },
                        {
                            label: 'Consume Rate',
                            data: [],
                            backgroundColor: 'rgba(255, 99, 132, 0.6)'
                        }
                    ]
                },
                options: {
                    responsive: true,
                    plugins: {
                        title: {
                            display: true,
                            text: 'Throughput Rates'
                        }
                    }
                }
            });
        }

        // Update system stats
        function updateSystemStats(metrics) {
            const system = metrics.system;
            const statsGrid = document.getElementById('system-stats');
            
            statsGrid.innerHTML = [
                '<div class="stat-card">',
                '<div class="stat-value">' + formatUptime(system.uptime) + '</div>',
                '<div class="stat-label">Uptime</div>',
                '</div>',
                '<div class="stat-card">',
                '<div class="stat-value">' + system.total_messages.toLocaleString() + '</div>',
                '<div class="stat-label">Total Messages</div>',
                '</div>',
                '<div class="stat-card">',
                '<div class="stat-value">' + system.active_channels + '</div>',
                '<div class="stat-label">Active Channels</div>',
                '</div>',
                '<div class="stat-card">',
                '<div class="stat-value">' + system.active_consumers + '</div>',
                '<div class="stat-label">Active Consumers</div>',
                '</div>',
                '<div class="stat-card">',
                '<div class="stat-value">' + formatBytes(system.memory_usage) + '</div>',
                '<div class="stat-label">Memory Usage</div>',
                '</div>',
                '<div class="stat-card">',
                '<div class="stat-value">' + system.goroutine_count + '</div>',
                '<div class="stat-label">Goroutines</div>',
                '</div>'
            ].join('');
        }

        // Update channels table
        function updateChannelsTable(channels) {
            const tbody = document.getElementById('channels-body');
            let html = '';
            
            for (const channelName in channels) {
                if (channels.hasOwnProperty(channelName)) {
                    const channel = channels[channelName];
                    html += [
                        '<tr>',
                        '<td>' + channel.name + '</td>',
                        '<td>' + channel.messages_published.toLocaleString() + '</td>',
                        '<td>' + channel.messages_consumed.toLocaleString() + '</td>',
                        '<td>' + channel.messages_pending.toLocaleString() + '</td>',
                        '<td>' + channel.messages_failed.toLocaleString() + '</td>',
                        '<td>' + channel.subscriber_count + '</td>',
                        '<td>' + formatTime(channel.last_published) + '</td>',
                        '</tr>'
                    ].join('');
                }
            }
            
            tbody.innerHTML = html;
        }

        // Update consumers table
        function updateConsumersTable(consumers) {
            const tbody = document.getElementById('consumers-body');
            let html = '';
            
            for (const consumerId in consumers) {
                if (consumers.hasOwnProperty(consumerId)) {
                    const consumer = consumers[consumerId];
                    const statusClass = consumer.status === 'online' ? 'status-online' : 'status-offline';
                    html += [
                        '<tr>',
                        '<td>' + consumer.id + '</td>',
                        '<td>' + consumer.channel + '</td>',
                        '<td class="' + statusClass + '">' + consumer.status + '</td>',
                        '<td>' + consumer.messages_processed.toLocaleString() + '</td>',
                        '<td>' + (consumer.processing_rate ? consumer.processing_rate.toFixed(2) : '0') + '/s</td>',
                        '<td>' + formatTime(consumer.last_active) + '</td>',
                        '<td>' + formatUptime(Date.now() - new Date(consumer.start_time).getTime()) + '</td>',
                        '</tr>'
                    ].join('');
                }
            }
            
            tbody.innerHTML = html;
        }

        // Update charts
        function updateCharts(metrics) {
            const now = new Date().toLocaleTimeString();
            
            // Update message flow chart
            messageData.labels.push(now);
            messageData.published.push(metrics.system.total_messages);
            
            let pendingTotal = 0;
            for (const channelName in metrics.channels) {
                if (metrics.channels.hasOwnProperty(channelName)) {
                    pendingTotal += metrics.channels[channelName].messages_pending;
                }
            }
            messageData.consumed.push(metrics.system.total_messages - pendingTotal);
            
            // Keep only last 20 data points
            if (messageData.labels.length > 20) {
                messageData.labels.shift();
                messageData.published.shift();
                messageData.consumed.shift();
            }
            
            messageChart.update();
            
            // Update throughput chart
            const channels = [];
            for (const channelName in metrics.channels) {
                if (metrics.channels.hasOwnProperty(channelName)) {
                    channels.push(metrics.channels[channelName]);
                }
            }
            
            throughputChart.data.labels = channels.map(function(ch) { return ch.name; });
            throughputChart.data.datasets[0].data = channels.map(function(ch) { return ch.publish_rate || 0; });
            throughputChart.data.datasets[1].data = channels.map(function(ch) { return ch.consume_rate || 0; });
            throughputChart.update();
        }

        // Utility functions
        function formatUptime(ms) {
            const seconds = Math.floor(ms / 1000);
            const hours = Math.floor(seconds / 3600);
            const minutes = Math.floor((seconds % 3600) / 60);
            const secs = seconds % 60;
            return hours.toString().padStart(2, '0') + ':' + minutes.toString().padStart(2, '0') + ':' + secs.toString().padStart(2, '0');
        }

        function formatBytes(bytes) {
            const sizes = ['Bytes', 'KB', 'MB', 'GB'];
            if (bytes === 0) return '0 Bytes';
            const i = Math.floor(Math.log(bytes) / Math.log(1024));
            return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i];
        }

        function formatTime(timestamp) {
            if (!timestamp) return 'Never';
            return new Date(timestamp).toLocaleTimeString();
        }

        // Fetch and update data
        async function updateData() {
            try {
                const response = await fetch('/api/metrics');
                const metrics = await response.json();
                
                updateSystemStats(metrics);
                updateChannelsTable(metrics.channels);
                updateConsumersTable(metrics.consumers);
                updateCharts(metrics);
            } catch (error) {
                console.error('Failed to fetch metrics:', error);
            }
        }

        // Initialize and start periodic updates
        document.addEventListener('DOMContentLoaded', function() {
            initCharts();
            updateData();
            setInterval(updateData, 2000); // Update every 2 seconds
        });
    </script>
</body>
</html>`
