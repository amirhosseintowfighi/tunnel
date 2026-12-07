// rea decompile_all
// name: main.(*flowQueue).pop
// address: 0x6d6680
// body: available
// range: 0x6d6680-0x6d68b2 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__pop(main_flowQueue *q,int lane,main_packetFlow *flow,__uint8 ~r0)

{
  main_queuedPacket *pmVar1;
  uint dstLen;
  uint extraout_RAX;
  main_flowQueue *extraout_RAX_00;
  main_packetFlow *extraout_RCX;
  int iVar2;
  uint extraout_RBX;
  undefined1 *puVar3;
  undefined1 *unaff_RBP;
  undefined1 *puVar4;
  uint ~r0_00;
  main_queuedPacket *pmVar5;
  uint uVar6;
  int iVar7;
  int unaff_R14;
  uint8 *in_XMM15_Qa;
  time_Location *in_XMM15_Qb;
  int packet_len;
  int packet_cap;
  uint8 *packet_ptr;
  
  do {
                    /* Unresolved local var: []uint8 packet@[???] */
    puVar3 = (undefined1 *)register0x00000020;
    puVar4 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar4 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      uVar6 = flow->head;
      if (uVar6 < (uint)(flow->packets).len) {
        *(main_flowQueue **)((int)register0x00000020 + 8) = q;
        *(int *)((int)register0x00000020 + 0x10) = lane;
        *(main_packetFlow **)((int)register0x00000020 + 0x18) = flow;
        pmVar1 = (flow->packets).array;
        pmVar5 = pmVar1 + uVar6;
        iVar7 = pmVar1[uVar6].data.len;
        *(int *)((int)register0x00000020 + -0x30) = iVar7;
        *(uint8 **)((int)register0x00000020 + -0x18) = pmVar1[uVar6].data.array;
        *(int *)((int)register0x00000020 + -0x28) = pmVar1[uVar6].data.cap;
        if (runtime_writeBarrier._0_4_ != 0) {
          *(main_queuedPacket **)((int)register0x00000020 + -0x10) = pmVar5;
          *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d6705;
          runtime_wbZero((internal_abi_Type *)&DAT_00aa0aa8,pmVar5);
          q = *(main_flowQueue **)((int)register0x00000020 + 8);
          flow = *(main_packetFlow **)((int)register0x00000020 + 0x18);
          lane = *(uint *)((int)register0x00000020 + 0x10);
          pmVar5 = *(main_queuedPacket **)((int)register0x00000020 + -0x10);
          iVar7 = *(int *)((int)register0x00000020 + -0x30);
        }
        (pmVar5->data).array = in_XMM15_Qa;
        (pmVar5->data).len = (int)in_XMM15_Qb;
        (pmVar5->data).cap = (int)in_XMM15_Qa;
        (pmVar5->at).wall = (uint64)in_XMM15_Qb;
        (pmVar5->at).ext = (int64)in_XMM15_Qa;
        (pmVar5->at).loc = in_XMM15_Qb;
        flow->head = flow->head + 1;
        flow->bytes = flow->bytes - iVar7;
        q->bytes[lane == 1] = q->bytes[lane == 1] - iVar7;
        if ((uint)lane < 3) {
          q->slotBytes[lane] = q->slotBytes[lane] - iVar7;
          uVar6 = flow->head;
          dstLen = (flow->packets).len;
          if (uVar6 == dstLen) {
            *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d685a;
            main___flowQueue__remove(q,lane,flow);
            return;
          }
          if (((int)uVar6 < 0x40) || ((int)(uVar6 * 2) < (int)dstLen)) goto LAB_006d684e;
                    /* Unresolved local var: int n@[???] */
          if (uVar6 <= dstLen) {
            pmVar5 = (flow->packets).array;
            ~r0_00 = (int)(uVar6 - (flow->packets).cap) >> 0x3f & uVar6 * 0x30;
            *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d67d9;
            runtime_typedslicecopy
                      ((internal_abi_Type *)&DAT_00aa0aa8,pmVar5,dstLen,
                       (void *)((int)&(pmVar5->data).array + ~r0_00),dstLen - uVar6,~r0_00);
            flow = *(main_packetFlow **)((int)register0x00000020 + 0x18);
            uVar6 = (flow->packets).len;
            if (extraout_RAX <= uVar6) {
              pmVar5 = (flow->packets).array;
              iVar7 = (flow->packets).cap;
              iVar2 = uVar6 - extraout_RAX;
              uVar6 = extraout_RAX;
              if (iVar2 != 0) {
                *(uint *)((int)register0x00000020 + -0x20) = extraout_RAX;
                *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d6825;
                runtime_memclrHasPointers
                          ((void *)((int)&(pmVar5->data).array +
                                   ((int)(extraout_RAX - iVar7) >> 0x3f & extraout_RAX * 0x30)),
                           iVar2 * 0x30);
                flow = *(main_packetFlow **)((int)register0x00000020 + 0x18);
                uVar6 = *(uint *)((int)register0x00000020 + -0x20);
              }
              if (uVar6 <= (uint)(flow->packets).cap) {
                (flow->packets).len = uVar6;
                flow->head = 0;
                q = *(main_flowQueue **)((int)register0x00000020 + 8);
                lane = *(uint *)((int)register0x00000020 + 0x10);
LAB_006d684e:
                *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d6853;
                main___flowQueue__headChanged(q,lane,flow);
                return;
              }
              *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d6874;
              runtime_panicBounds();
            }
            *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d6879;
            runtime_panicBounds();
          }
          *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d687e;
          runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d6885;
        runtime_panicBounds();
      }
      puVar3 = (undefined1 *)((int)register0x00000020 + -0x58);
      *(undefined8 *)((int)register0x00000020 + -0x60) = 0x6d688a;
      runtime_panicBounds();
      q = extraout_RAX_00;
      flow = extraout_RCX;
      lane = extraout_RBX;
    }
    *(main_flowQueue **)(puVar3 + 8) = q;
    *(int *)(puVar3 + 0x10) = lane;
    *(main_packetFlow **)(puVar3 + 0x18) = flow;
    *(undefined8 *)(puVar3 + -8) = 0x6d689f;
    runtime_morestack_noctxt();
    q = *(main_flowQueue **)(puVar3 + 8);
    lane = *(int *)(puVar3 + 0x10);
    flow = *(main_packetFlow **)(puVar3 + 0x18);
    register0x00000020 = (BADSPACEBASE *)puVar3;
    unaff_RBP = puVar4;
  } while( true );
}

