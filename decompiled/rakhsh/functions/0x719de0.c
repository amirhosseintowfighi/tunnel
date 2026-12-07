// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress
// address: 0x719de0
// body: available
// range: 0x719de0-0x71a0fd inclusive
// range: 0x71a100-0x71a53b inclusive
// range: 0x71a540-0x71a7dc inclusive
// range: 0x71a7e0-0x71ad8c inclusive
// range: 0x71adac-0x71ae45 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x71ad88 to 0x44a020 runtime::runtime.panicdivide (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0071aa68) */
/* WARNING: Removing unreachable block (ram,0x0071a916) */
/* WARNING: Removing unreachable block (ram,0x0071a7e0) */
/* WARNING: Removing unreachable block (ram,0x0071a540) */
/* WARNING: Removing unreachable block (ram,0x0071a456) */
/* WARNING: Removing unreachable block (ram,0x0071a376) */
/* WARNING: Removing unreachable block (ram,0x0071a28e) */
/* WARNING: Removing unreachable block (ram,0x00719e7c) */
/* WARNING: Removing unreachable block (ram,0x0071a222) */
/* WARNING: Removing unreachable block (ram,0x0071a302) */
/* WARNING: Removing unreachable block (ram,0x0071a3e5) */
/* WARNING: Removing unreachable block (ram,0x0071a4c9) */
/* WARNING: Removing unreachable block (ram,0x0071a6ee) */
/* WARNING: Removing unreachable block (ram,0x0071a872) */
/* WARNING: Removing unreachable block (ram,0x0071a9c5) */
/* WARNING: Removing unreachable block (ram,0x0071ab0f) */
/* Golang function info: {@address 00a644d0 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:252
   Golang stacktrace signature: [partial] func
   pxcloud-next/internal/tunnel.runSessionWithIngress(struct? {???, ???}) ??? */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress
                (context_Context_itab *param_1,unsafe_Pointer param_2,net_Conn_itab *param_3,
                unsafe_Pointer param_4,io_Writer_itab *param_5,unsafe_Pointer param_6,
                runtime_hchan *param_7,runtime_hchan *param_8,runtime_hchan *param_9,
                undefined8 param_10)

{
  char *pcVar1;
  context_Context parent;
  pxcloud_next_internal_tunnel_Config *ppVar2;
  error_itab **ppeVar3;
  bool bVar4;
  pxcloud_next_internal_tunnel_Config *ppVar5;
  int size;
  struct___F_uintptr__X0_<_chan_tunnel_packet__ *psVar6;
  struct___F_uintptr__X0_chan_tunnel_packet__ *psVar7;
  struct___F_uintptr__X0__tunnel_muxPC__ *psVar8;
  struct___F_uintptr__X0_context_Context__X1_<_chan_tunnel_packet__X2_<_chan_tunnel_packet__X3_uint64__X4_*tunnel_Stats__X5_*tunnel_Config__X6_chan_tunnel_packet__X7_chan_tunnel_packet__X8_chan_tunnel_packet__
  *psVar9;
  struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__X3__kcp_UDPSession__
  *psVar10;
  struct___F_uintptr__X0__kcp_UDPSession__X1__tunnel_Config__X2__tunnel_receiveQueue__ *psVar11;
  struct___F_uintptr__X0_net_Conn__X1__tunnel_Stats__X2__tunnel_muxPC__X3__tunnel_Config__X4__tunnel_receiveQueue__X5_chan_tunnel_packet__
  *psVar12;
  struct___F_uintptr__X0__tunnel_receiveQueue__X1_context_Context__X2_io_Writer__ *psVar13;
  struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__ *psVar14;
  struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
  *psVar15;
  context_CancelFunc *_context;
  undefined8 *puVar16;
  int iVar17;
  undefined8 *puVar18;
  sdword sVar19;
  error_itab *peVar20;
  unsafe_Pointer pvVar21;
  multireturn_context_Context_context_CancelFunc___ mVar22;
  multireturn_int_bool_ mVar23;
  uint64 in_stack_000000f0;
  pxcloud_next_internal_tunnel_Stats *in_stack_000000f8;
  context_Context_itab *pcStack0000000000000100;
  unsafe_Pointer pvStack0000000000000108;
  net_Conn_itab *pnStack0000000000000110;
  unsafe_Pointer pvStack0000000000000118;
  io_Writer_itab *piStack0000000000000120;
  unsafe_Pointer pvStack0000000000000128;
  runtime_hchan *prStack0000000000000130;
  runtime_hchan *prStack0000000000000138;
  runtime_hchan *prStack0000000000000140;
  error_itab *local_310;
  unsafe_Pointer pvStack_308;
  undefined1 local_290 [119];
  undefined1 local_219;
  uint16 local_218 [4];
  int local_210;
  context_Context_itab *local_208;
  kcp_UDPSession *local_200;
  error local_1f8;
  pxcloud_next_internal_tunnel_receiveQueue *local_1e8;
  runtime_hchan *local_1e0;
  pxcloud_next_internal_tunnel_muxPC *local_1d8;
  runtime_hchan *local_1d0;
  runtime_hchan *local_1c8;
  runtime_hchan *local_1c0;
  context_CancelFunc *local_1b8;
  undefined8 local_1b0 [14];
  int local_140;
  int local_f8;
  runtime_hchan *local_c8;
  unsafe_Pointer local_c0;
  runtime_scase local_b8;
  <_chan_struct___ local_a8;
  unsafe_Pointer pvStack_a0;
  code *local_98;
  context_CancelFunc *local_90;
  pxcloud_next_internal_tunnel_muxPC *local_88;
  net_Conn_itab *local_80;
  unsafe_Pointer local_78;
  kcp_UDPSession *local_70;
  io_Writer_itab *local_68;
  unsafe_Pointer local_60;
  sync_WaitGroup *local_58;
  pxcloud_next_internal_tunnel_Stats *local_50;
  code *local_48;
  sync_WaitGroup *local_40;
  runtime_hchan *local_38;
  error_itab *local_30;
  unsafe_Pointer pvStack_28;
  pxcloud_next_internal_tunnel_Config *local_20;
  error_itab *local_18;
  code **ppcStack_10;
  
  peVar20 = (error_itab *)0x0;
  pvVar21 = (unsafe_Pointer)0x0;
  pcStack0000000000000100 = param_1;
  pnStack0000000000000110 = param_3;
  pvStack0000000000000108 = param_2;
  piStack0000000000000120 = param_5;
  pvStack0000000000000118 = param_4;
  pvStack0000000000000128 = param_6;
  prStack0000000000000130 = param_7;
  prStack0000000000000138 = param_8;
  prStack0000000000000140 = param_9;
  while (local_290 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_219 = 0;
  local_18 = peVar20;
  ppcStack_10 = pvVar21;
  local_1f8.tab = peVar20;
  local_1f8.data = pvVar21;
  local_20 = runtime::runtime_newobject(&pxcloud_next_internal_tunnel_Config___Struct_type.Type);
  sVar19 = 3;
  ppVar2 = local_20;
  puVar18 = &param_10;
  do {
    puVar16 = puVar18;
    ppVar5 = ppVar2;
    iVar17 = puVar16[1];
    (ppVar5->Role).str = (char *)*puVar16;
    (ppVar5->Role).len = iVar17;
    iVar17 = puVar16[3];
    (ppVar5->Listen).str = (char *)puVar16[2];
    (ppVar5->Listen).len = iVar17;
    iVar17 = puVar16[5];
    (ppVar5->Peer).str = (char *)puVar16[4];
    (ppVar5->Peer).len = iVar17;
    iVar17 = puVar16[7];
    (ppVar5->Carrier).str = (char *)puVar16[6];
    (ppVar5->Carrier).len = iVar17;
    sVar19 = sVar19 + -1;
    ppVar2 = (pxcloud_next_internal_tunnel_Config *)&ppVar5->Profile;
    puVar18 = puVar16 + 8;
  } while (sVar19 != 0);
  iVar17 = puVar16[9];
  (ppVar5->Profile).str = (char *)puVar16[8];
  (ppVar5->Profile).len = iVar17;
  iVar17 = puVar16[0xb];
  (ppVar5->Tun).str = (char *)puVar16[10];
  (ppVar5->Tun).len = iVar17;
  pcVar1 = (char *)puVar16[0xc];
  (ppVar5->Tun).len = puVar16[0xb];
  (ppVar5->Address).str = pcVar1;
  parent.data = pvStack0000000000000108;
  parent.tab = pcStack0000000000000100;
  mVar22 = context::context_WithCancel(parent);
  local_1b8 = mVar22.~r1;
  local_c0 = mVar22.~r0.data;
  local_208 = mVar22.~r0.tab;
  local_219 = 1;
  local_18 = (error_itab *)local_1b8;
  local_1d8 = (pxcloud_next_internal_tunnel_muxPC *)
              pxcloud_next_internal_tunnel_newMux(local_208,local_c0,in_stack_000000f8);
  local_310 = peVar20;
  pvStack_308 = pvVar21;
  local_200 = (kcp_UDPSession *)
              github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5_newUDPSession
                        (1,10,2,0,&
                                  _pxcloud_next_internal_tunnel_muxPC__implements__net_PacketConn__itab
                         ,local_1d8,1,&net::_net_UDPAddr__implements__net_Addr__itab,local_1d8->addr
                        );
  github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetStreamMode(local_200);
  github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetWindowSize
            (local_200,0x100,0x100);
  github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetNoDelay(local_200);
  github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetACKNoDelay(local_200);
  github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetWriteDelay(local_200);
  bVar4 = github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__SetMtu
                    (local_200,0x474);
  if (!bVar4) {
    github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__Close(local_200);
    local_1f8.data = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (((errors_errorString *)local_1f8.data)->s).len = 0x10;
    (((errors_errorString *)local_1f8.data)->s).str = &DAT_008230c4;
    local_1f8.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    local_219 = 0;
    (*(code *)local_18->Inter)(local_1f8.data);
    return local_1f8;
  }
  local_1c8 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x40);
  if (local_20->TCPDatagrams == false) {
    local_c8 = (runtime_hchan *)0x0;
  }
  else {
    local_c8 = prStack0000000000000140;
    if (prStack0000000000000140 == (runtime_hchan *)0x0) {
      sVar19 = 3;
      ppVar2 = local_20;
      puVar18 = local_1b0;
      do {
        puVar16 = puVar18;
        ppVar5 = ppVar2;
        iVar17 = (ppVar5->Role).len;
        *puVar16 = (ppVar5->Role).str;
        puVar16[1] = iVar17;
        iVar17 = (ppVar5->Listen).len;
        puVar16[2] = (ppVar5->Listen).str;
        puVar16[3] = iVar17;
        iVar17 = (ppVar5->Peer).len;
        puVar16[4] = (ppVar5->Peer).str;
        puVar16[5] = iVar17;
        iVar17 = (ppVar5->Carrier).len;
        puVar16[6] = (ppVar5->Carrier).str;
        puVar16[7] = iVar17;
        sVar19 = sVar19 + -1;
        ppVar2 = (pxcloud_next_internal_tunnel_Config *)&ppVar5->Profile;
        puVar18 = puVar16 + 8;
      } while (sVar19 != 0);
      iVar17 = (ppVar5->Profile).len;
      puVar16[8] = (ppVar5->Profile).str;
      puVar16[9] = iVar17;
      iVar17 = (ppVar5->Tun).len;
      puVar16[10] = (ppVar5->Tun).str;
      puVar16[0xb] = iVar17;
      pcVar1 = (ppVar5->Address).str;
      puVar16[0xb] = (ppVar5->Tun).len;
      puVar16[0xc] = pcVar1;
      iVar17 = (local_140 + 0x51) * 8000;
      if (iVar17 == 0) {
                    /* WARNING: Subroutine does not return */
        runtime::runtime_panicdivide();
      }
      if (iVar17 == -1) {
        size = local_f8 * -100000000;
      }
      else {
        size = (local_f8 * 100000000) / iVar17;
      }
      if (size < 1) {
        size = 1;
      }
      else if (0x1000 < size) {
        size = 0x1000;
      }
      local_c8 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,size);
    }
  }
  local_1c0 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,8);
  local_1e0 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x80);
  sVar19 = 3;
  ppeVar3 = &local_310;
  ppVar2 = local_20;
  do {
    ppVar5 = ppVar2;
    puVar18 = ppeVar3;
    iVar17 = (ppVar5->Role).len;
    *puVar18 = (ppVar5->Role).str;
    puVar18[1] = iVar17;
    iVar17 = (ppVar5->Listen).len;
    puVar18[2] = (ppVar5->Listen).str;
    puVar18[3] = iVar17;
    iVar17 = (ppVar5->Peer).len;
    puVar18[4] = (ppVar5->Peer).str;
    puVar18[5] = iVar17;
    iVar17 = (ppVar5->Carrier).len;
    puVar18[6] = (ppVar5->Carrier).str;
    puVar18[7] = iVar17;
    sVar19 = sVar19 + -1;
    ppeVar3 = (error_itab **)(puVar18 + 8);
    ppVar2 = (pxcloud_next_internal_tunnel_Config *)&ppVar5->Profile;
  } while (sVar19 != 0);
  iVar17 = (ppVar5->Profile).len;
  puVar18[8] = (ppVar5->Profile).str;
  puVar18[9] = iVar17;
  iVar17 = (ppVar5->Tun).len;
  puVar18[10] = (ppVar5->Tun).str;
  puVar18[0xb] = iVar17;
  pcVar1 = (ppVar5->Address).str;
  puVar18[0xb] = (ppVar5->Tun).len;
  puVar18[0xc] = pcVar1;
  local_1e8 = (pxcloud_next_internal_tunnel_receiveQueue *)
              pxcloud_next_internal_tunnel_newReceiveQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(prStack0000000000000130);
  psVar6 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_<_chan_tunnel_packet_____Struct_type.Type);
  psVar6->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func1;
  psVar6->X0 = prStack0000000000000130;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(prStack0000000000000138);
  psVar6 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_<_chan_tunnel_packet_____Struct_type.Type);
  psVar6->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func2;
  psVar6->X0 = prStack0000000000000138;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(local_1c8);
  psVar7 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_chan_tunnel_packet_____Struct_type.Type);
  psVar7->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func3;
  psVar7->X0 = local_1c8;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(local_c8);
  psVar7 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_chan_tunnel_packet_____Struct_type.Type);
  psVar7->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func4;
  psVar7->X0 = local_c8;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(local_1e0);
  psVar7 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_chan_tunnel_packet_____Struct_type.Type);
  psVar7->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func5;
  psVar7->X0 = local_1e0;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(local_1c0);
  psVar7 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_chan_tunnel_packet_____Struct_type.Type);
  psVar7->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func6;
  psVar7->X0 = local_1c0;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(local_1d8->wire);
  psVar8 = runtime::runtime_newobject(&struct___F_uintptr__X0__tunnel_muxPC_____Struct_type.Type);
  psVar8->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func7;
  psVar8->X0 = local_1d8;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  local_210 = runtime::runtime_chancap(local_1d8->incoming);
  psVar8 = runtime::runtime_newobject(&struct___F_uintptr__X0__tunnel_muxPC_____Struct_type.Type);
  psVar8->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func8;
  psVar8->X0 = local_1d8;
  pxcloud_next_internal_tunnel___Stats__bindQueue(in_stack_000000f8);
  pxcloud_next_internal_tunnel___Stats__bindKCPTiming(in_stack_000000f8);
  local_1d0 = runtime::runtime_makechan(&chan_error___Chan_type,8);
  local_58 = runtime::runtime_newobject(&sync::sync_WaitGroup___Struct_type.Type);
  local_48 = pxcloud_next_internal_tunnel_runSessionWithIngress_func9;
  local_38 = local_1d0;
  local_98 = pxcloud_next_internal_tunnel_runSessionWithIngress_func10;
  local_90 = local_1b8;
  local_88 = local_1d8;
  local_80 = pnStack0000000000000110;
  local_78 = pvStack0000000000000118;
  local_70 = local_200;
  local_68 = piStack0000000000000120;
  local_60 = pvStack0000000000000128;
  local_50 = in_stack_000000f8;
  ppcStack_10 = &local_98;
  local_219 = 3;
  local_40 = local_58;
  psVar9 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_context_Context__X1_<_chan_tunnel_packet__X2_<_chan_tunnel_packet__X3_uint64__X4_*tunnel_Stats__X5_*tunnel_Config__X6_chan_tunnel_packet__X7_chan_tunnel_packet__X8_chan_tunnel_packet_____Struct_type
                       .Type);
  psVar9->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func11;
  (psVar9->X0).tab = local_208;
  (psVar9->X0).data = local_c0;
  psVar9->X1 = prStack0000000000000130;
  psVar9->X2 = prStack0000000000000138;
  psVar9->X3 = in_stack_000000f0;
  psVar9->X4 = in_stack_000000f8;
  psVar9->X5 = local_20;
  psVar9->X6 = local_c8;
  psVar9->X7 = local_1c8;
  psVar9->X8 = local_1e0;
  (*local_48)();
  psVar10 = runtime::runtime_newobject
                      (&struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__X3__kcp_UDPSession_____Struct_type
                        .Type);
  psVar10->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func12;
  (psVar10->X0).tab = local_208;
  (psVar10->X0).data = local_c0;
  psVar10->X1 = local_1e0;
  psVar10->X2 = in_stack_000000f8;
  psVar10->X3 = local_200;
  (*local_48)();
  psVar11 = runtime::runtime_newobject
                      (&struct___F_uintptr__X0__kcp_UDPSession__X1__tunnel_Config__X2__tunnel_receiveQueue_____Struct_type
                        .Type);
  psVar11->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func13;
  psVar11->X0 = local_200;
  psVar11->X1 = local_20;
  psVar11->X2 = local_1e8;
  (*local_48)();
  psVar12 = runtime::runtime_newobject
                      (&struct___F_uintptr__X0_net_Conn__X1__tunnel_Stats__X2__tunnel_muxPC__X3__tunnel_Config__X4__tunnel_receiveQueue__X5_chan_tunnel_packet_____Struct_type
                        .Type);
  psVar12->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func14;
  (psVar12->X0).tab = pnStack0000000000000110;
  (psVar12->X0).data = pvStack0000000000000118;
  psVar12->X1 = in_stack_000000f8;
  psVar12->X2 = local_1d8;
  psVar12->X3 = local_20;
  psVar12->X4 = local_1e8;
  psVar12->X5 = local_1c0;
  (*local_48)();
  psVar13 = runtime::runtime_newobject
                      (&struct___F_uintptr__X0__tunnel_receiveQueue__X1_context_Context__X2_io_Writer_____Struct_type
                        .Type);
  psVar13->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func15;
  psVar13->X0 = local_1e8;
  (psVar13->X1).tab = local_208;
  (psVar13->X1).data = local_c0;
  (psVar13->X2).tab = piStack0000000000000120;
  (psVar13->X2).data = pvStack0000000000000128;
  (*local_48)();
  psVar14 = runtime::runtime_newobject
                      (&struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats_____Struct_type
                        .Type);
  psVar14->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func16;
  (psVar14->X0).tab = local_208;
  (psVar14->X0).data = local_c0;
  psVar14->X1 = local_1c0;
  psVar14->X2 = in_stack_000000f8;
  (*local_48)();
  psVar15 = runtime::runtime_newobject
                      (&struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn_____Struct_type
                        .Type);
  psVar15->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func17;
  psVar15->X0 = local_20;
  (psVar15->X1).tab = local_208;
  (psVar15->X1).data = local_c0;
  psVar15->X2 = local_1c0;
  psVar15->X3 = local_1c8;
  psVar15->X4 = local_1d8;
  psVar15->X5 = local_c8;
  psVar15->X6 = in_stack_000000f0;
  psVar15->X7 = in_stack_000000f8;
  (psVar15->X8).tab = pnStack0000000000000110;
  (psVar15->X8).data = pvStack0000000000000118;
  (*local_48)();
  local_a8 = (*local_208->Done)(local_c0);
  local_b8.c = local_1d0;
  local_b8.elem = &local_30;
  pvStack_a0 = pvVar21;
  local_30 = peVar20;
  pvStack_28 = pvVar21;
  mVar23 = runtime::runtime_selectgo(&local_b8,local_218,(uintptr *)0x0,0,2,true);
  if (mVar23.~r0 == 0) {
    local_1f8.data = pvStack_28;
    local_1f8.tab = local_30;
    local_219 = 1;
    (**ppcStack_10)(*ppcStack_10,mVar23.~r1);
    local_219 = 0;
    (*(code *)local_18->Inter)((context_CancelFunc *)local_18->Inter);
    return local_1f8;
  }
  local_1f8 = (*local_208->Err)(local_c0);
  local_219 = 1;
  _context = (context_CancelFunc *)(**ppcStack_10)();
  local_219 = 0;
  (*(code *)local_18->Inter)(_context);
  return local_1f8;
}

