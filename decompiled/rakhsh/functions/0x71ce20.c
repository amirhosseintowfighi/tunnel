// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func11
// address: 0x71ce20
// body: available
// range: 0x71ce20-0x71d289 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64748 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:318
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func11() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

undefined1  [16]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func11
          (struct___F_uintptr__X0_context_Context__X1_<_chan_tunnel_packet__X2_<_chan_tunnel_packet__X3_uint64__X4_*tunnel_Stats__X5_*tunnel_Config__X6_chan_tunnel_packet__X7_chan_tunnel_packet__X8_chan_tunnel_packet__
           *_context)

{
  sync_atomic_Uint64 *psVar1;
  undefined1 auVar2 [16];
  time_Time t;
  char cVar3;
  undefined4 uVar4;
  uint8 (*extraout_RAX) [1];
  time_Duration tVar5;
  uint8 (*oldPtr) [1];
  int extraout_RCX;
  int iVar6;
  uint8 (*pauVar7) [1];
  char extraout_BL;
  int extraout_RBX;
  int iVar8;
  undefined8 extraout_RSI;
  undefined8 extraout_RDI;
  time_Location *extraout_R8;
  uint64 extraout_R9;
  undefined1 extraout_R10B;
  __uint8 _Var9;
  pxcloud_next_internal_tunnel_Stats *local_158;
  undefined8 local_150;
  undefined8 local_f8;
  uint64 local_f0;
  context_Context_itab *local_e8;
  int local_e0;
  int local_d8;
  pxcloud_next_internal_tunnel_Stats *local_d0;
  chan_tunnel_packet local_c8;
  uint8 (*local_c0) [1];
  int iStack_b8;
  int local_b0;
  undefined8 uStack_a8;
  undefined8 local_a0;
  time_Location *ptStack_98;
  uint64 local_90;
  undefined8 uStack_88;
  <_chan_tunnel_packet local_80;
  <_chan_tunnel_packet local_78;
  chan_tunnel_packet local_70;
  unsafe_Pointer local_68;
  chan_tunnel_packet local_60;
  uint8 (*local_58) [1];
  uint8 (*local_50) [1];
  int iStack_48;
  int local_40;
  undefined8 uStack_38;
  undefined8 local_30;
  time_Location *ptStack_28;
  uint64 local_20;
  undefined1 uStack_18;
  undefined7 uStack_17;
  pxcloud_next_internal_tunnel_Config *local_10;
  
  while (&local_d8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_d0 = _context->X4;
  local_10 = _context->X5;
  local_80 = _context->X2;
  local_f0 = _context->X3;
  local_60 = _context->X6;
  local_70 = _context->X7;
  local_c8 = _context->X8;
  local_e8 = (_context->X0).tab;
  local_68 = (_context->X0).data;
  local_78 = _context->X1;
  local_f8 = 0;
  while( true ) {
    pxcloud_next_internal_tunnel___inputScheduler__next(&local_f8);
    auVar2._8_8_ = local_150;
    auVar2._0_8_ = local_158;
    uStack_88 = CONCAT71(uStack_17,extraout_R10B);
    if (local_158 != (pxcloud_next_internal_tunnel_Stats *)0x0) break;
    local_c0 = extraout_RAX;
    iStack_b8 = extraout_RBX;
    local_b0 = extraout_RCX;
    uStack_a8 = extraout_RDI;
    local_a0 = extraout_RSI;
    ptStack_98 = extraout_R8;
    local_90 = extraout_R9;
    local_50 = extraout_RAX;
    iStack_48 = extraout_RBX;
    local_40 = extraout_RCX;
    uStack_38 = extraout_RDI;
    local_30 = extraout_RSI;
    ptStack_28 = extraout_R8;
    local_20 = extraout_R9;
    uStack_18 = extraout_R10B;
    if (extraout_R9 == local_f0) {
      t.ext = extraout_RSI;
      t.wall = extraout_RDI;
      t.loc = extraout_R8;
      tVar5 = time::time_Since(t);
      if (tVar5 < 0xee6b281) {
        uVar4 = pxcloud_next_internal_tunnel_classifyLane
                          (local_c0,iStack_b8,local_b0,(local_10->Profile).str,
                           (local_10->Profile).len,local_10->TCPDatagrams);
        if ((extraout_BL == '\0') || (local_10->MTU < iStack_b8)) {
          LOCK();
          (local_d0->Invalid).v = (local_d0->Invalid).v + 1;
          UNLOCK();
        }
        else {
          cVar3 = (char)uVar4;
          uStack_88 = CONCAT71(uStack_88._1_7_,cVar3);
          if ((cVar3 == '\x01') || (cVar3 == '\x02')) {
            oldPtr = runtime::runtime_newobject(&_1_uint8___Array_type.Type);
            (*oldPtr)[0] = 2;
            if (iStack_b8 + 1U < 2) {
              iVar6 = 1;
              local_e0 = 1;
              pauVar7 = local_c0;
              iVar8 = iStack_b8;
            }
            else {
              local_d8 = iStack_b8;
              local_58 = local_c0;
              _Var9 = runtime::runtime_growslice
                                (oldPtr,iStack_b8 + 1U,1,iStack_b8,&uint8___Uint8_type);
              iVar6 = _Var9.cap;
              local_e0 = _Var9.len;
              oldPtr = (uint8 (*) [1])_Var9.array;
              pauVar7 = local_58;
              iVar8 = local_d8;
            }
            local_d8 = iVar6;
            local_58 = oldPtr;
            runtime::runtime_memmove(oldPtr + 1,pauVar7,iVar8);
            local_c0 = local_58;
            iStack_b8 = local_e0;
            local_b0 = local_d8;
            if (cVar3 == '\x02') {
              local_158 = local_d0;
              local_150 = 7;
              pxcloud_next_internal_tunnel_enqueue(local_60);
            }
            else {
              local_158 = local_d0;
              local_150 = 1;
              pxcloud_next_internal_tunnel_enqueue(local_70);
            }
          }
          else {
            local_158 = local_d0;
            local_150 = 2;
            pxcloud_next_internal_tunnel_enqueue
                      (local_c8,local_c0,iStack_b8,local_b0,uStack_a8,local_a0,ptStack_98,local_90,
                       uVar4);
          }
        }
      }
      else {
        LOCK();
        (local_d0->Drops).v = (local_d0->Drops).v + 1;
        UNLOCK();
        LOCK();
        psVar1 = (local_d0->diag).drops + 4;
        psVar1->v = psVar1->v + 1;
        UNLOCK();
      }
    }
    else {
      LOCK();
      (local_d0->Drops).v = (local_d0->Drops).v + 1;
      UNLOCK();
      LOCK();
      psVar1 = (local_d0->diag).drops + 3;
      psVar1->v = psVar1->v + 1;
      UNLOCK();
    }
  }
  return auVar2;
}

